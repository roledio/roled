package authorize

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/coreos/go-oidc"
	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/constants"
	"github.com/roledio/roled/auth/internal/constants/rediskeys"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
	"github.com/roledio/roled/auth/pkg/utils/encryptionutil"
	"github.com/roledio/roled/auth/pkg/utils/idutil"
	"github.com/roledio/roled/auth/pkg/utils/randstrutil"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type googleIDTokenValidator func(ctx context.Context, rawIDToken, clientID string) (*models.GoogleUserInfo, error)
type googleTokenExchanger func(ctx context.Context, config *oauth2.Config, code string) (*oauth2.Token, error)

var (
	validateGoogleIDToken  googleIDTokenValidator = defaultValidateGoogleIDToken
	exchangeGoogleAuthCode googleTokenExchanger   = func(ctx context.Context,
		config *oauth2.Config, code string) (*oauth2.Token, error) {
		return config.Exchange(ctx, code)
	}
)

const (
	googleOAuthStateExpiry = 10 * time.Minute
	googleProvider         = "google"
)

// InitiateGoogleOAuth initiates the Google OAuth flow
func (s *authorizeService) InitiateGoogleOAuth(ctx context.Context, req *models.GoogleOAuthRequest) (string, error) {
	// Validate the authorization request first
	project, _, _, err := s.validateAuthorizeRequest(ctx, &req.RenderAuthorizeRequest)
	if err != nil {
		return "", err
	}

	googleOAuthConfig, err := s.validateGoogleOAuthConnection(ctx, project)
	if err != nil {
		return "", err
	}

	// Generate a cryptographically random state for Google OAuth
	googleState := randstrutil.RandomBase64(32)

	// Store the authorization context in Redis
	transaction := &models.GoogleOAuthTransaction{
		ClientID:            req.ClientID,
		RedirectURI:         req.RedirectURI,
		State:               req.State,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		IsSignup:            req.IsSignup,
		CreatedAt:           time.Now(),
	}

	// Store in Redis with expiry
	err = s.rediService.SetData(ctx, rediskeys.GoogleOAuthTransaction(googleState), transaction, googleOAuthStateExpiry)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to store Google OAuth transaction in Redis", "error", err)
		return "", pkgerrors.ErrSystemError.WithError(err)
	}

	// Generate the authorization URL
	authURL := googleOAuthConfig.AuthCodeURL(googleState, oauth2.AccessTypeOffline)

	log.WithContext(ctx).Infow("Google OAuth initiated", "project_id", project.ID, "client_id", req.ClientID, "google_state", googleState)

	return authURL, nil
}

// HandleGoogleOAuthCallback handles the callback from Google OAuth
func (s *authorizeService) HandleGoogleOAuthCallback(ctx context.Context, req *models.GoogleOAuthCallbackRequest) (string, error) {
	// Retrieve the transaction from Redis
	cacheKey := rediskeys.GoogleOAuthTransaction(req.State)
	var transaction models.GoogleOAuthTransaction
	found, err := s.rediService.GetData(ctx, cacheKey, &transaction)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to retrieve Google OAuth transaction from Redis", "error", err)
		return "", pkgerrors.ErrSystemError.WithError(err)
	}
	if !found {
		log.WithContext(ctx).Errorw("Google OAuth transaction not found or expired", "state", req.State)
		return "", errors.ErrInvalidGoogleState
	}

	// Ensure transaction is deleted to prevent reuse (single-use)
	defer func() {
		err = s.rediService.DeleteManyWithContext(ctx, []string{cacheKey})
		if err != nil {
			log.WithContext(ctx).Warnw("Failed to delete Google OAuth transaction from Redis", "error", err)
		}
	}()

	// Validate the authorization request again (security check)
	renderReq := &models.RenderAuthorizeRequest{
		ClientID:            transaction.ClientID,
		RedirectURI:         transaction.RedirectURI,
		ResponseType:        "code",
		State:               transaction.State,
		CodeChallenge:       transaction.CodeChallenge,
		CodeChallengeMethod: transaction.CodeChallengeMethod,
		IsSignup:            transaction.IsSignup,
	}
	project, _, projectSetting, err := s.validateAuthorizeRequest(ctx, renderReq)
	if err != nil {
		return "", err
	}

	googleOAuthConfig, err := s.validateGoogleOAuthConnection(ctx, project)
	if err != nil {
		return "", err
	}

	// Exchange the authorization code for tokens
	token, err := exchangeGoogleAuthCode(ctx, googleOAuthConfig, req.Code)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to exchange Google authorization code", "error", err)
		return "", errors.ErrGoogleTokenExchangeFailed
	}

	// Extract and validate the ID token
	idToken, ok := token.Extra("id_token").(string)
	if !ok {
		log.WithContext(ctx).Errorw("No ID token in Google OAuth response")
		return "", errors.ErrGoogleIDTokenMissing
	}

	googleUserInfo, err := validateGoogleIDToken(ctx, idToken, googleOAuthConfig.ClientID)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to validate Google ID token", "error", err)
		return "", err
	}

	// Find or create user based on Google identity
	var redirectURL string
	err = s.registry.Tx(func(registry repositories.Registry) error {
		userIdentityRepo := registry.UserIdentityRepository()
		userRepo := registry.UserRepository()

		// Check if user identity already exists (identities are unique per provider + provider user ID)
		userIdentity, err := userIdentityRepo.FindByProviderAndProviderUserID(
			ctx, googleProvider, googleUserInfo.Sub)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to find user identity", "error", err)
			return pkgerrors.ErrSystemError.WithError(err)
		}

		var user *entities.User
		if userIdentity != nil {
			// User identity exists, get the user
			user, err = userRepo.FindByID(ctx, userIdentity.UserID)
			if err != nil {
				log.WithContext(ctx).Errorw("Failed to find user by ID", "error", err)
				return pkgerrors.ErrSystemError.WithError(err)
			}
			if user == nil {
				log.WithContext(ctx).Errorw("User not found for existing identity", "user_identity", userIdentity)
				return pkgerrors.ErrSystemError
			}
			if !user.IsActive {
				log.WithContext(ctx).Errorw("User is not active", "user_id", user.ID)
				return errors.ErrInvalidUserCredentials
			}
			// The user must be an active member of this project
			up, err := registry.UserProjectRepository().FindByProjectIDAndUserID(ctx, project.ID, user.ID)
			if err != nil {
				log.WithContext(ctx).Errorw("Failed to find user project", "error", err)
				return pkgerrors.ErrSystemError.WithError(err)
			}
			if up == nil || !up.IsActive {
				log.WithContext(ctx).Errorw("User is not an active member of the project", "user_id", user.ID, "project_id", project.ID)
				return errors.ErrInvalidUserCredentials
			}
		} else {
			// New user identity, create user
			user, err = s.createOrUpdateUserFromGoogle(ctx, registry, project, projectSetting, googleUserInfo)
			if err != nil {
				return err
			}
		}

		code, authCode := s.buildAuthCode(ctx, user, project, renderReq)
		authCodeRepo := registry.AuthCodeRepository()
		err = authCodeRepo.Create(ctx, authCode)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to create auth code", "error", err)
			return pkgerrors.ErrSystemError.WithError(err)
		}

		log.WithContext(ctx).Infow("Google OAuth callback handled successfully", "user_id", user.ID, "project_id", project.ID)

		// Build the redirect URL with the authorization code
		redirectURL = fmt.Sprintf("%s?code=%s", transaction.RedirectURI, code)
		if transaction.State != "" {
			redirectURL += "&state=" + transaction.State
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return redirectURL, nil
}

// createOrUpdateUserFromGoogle creates or updates a user from Google OAuth information
func (s *authorizeService) createOrUpdateUserFromGoogle(ctx context.Context, registry repositories.Registry, project *entities.Project, projectSetting *entities.ProjectSetting, googleUserInfo *models.GoogleUserInfo) (*entities.User, error) {
	userRepo := registry.UserRepository()
	userIdentityRepo := registry.UserIdentityRepository()

	// Check if user exists with the same email
	existingUser, err := userRepo.FindByAccountIDAndEmail(ctx, project.AccountID, googleUserInfo.Email)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to find user by email", "error", err)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}
	if existingUser != nil {
		// User exists with this email in the account, but must be a member of this project
		up, err := registry.UserProjectRepository().FindByProjectIDAndUserID(ctx, project.ID, existingUser.ID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to find user project", "error", err)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		if up == nil {
			log.WithContext(ctx).Errorw("User is not a member of the project", "user_id", existingUser.ID, "project_id", project.ID)
			return nil, errors.ErrInvalidUserCredentials
		}
		// Link the Google identity
		userIdentity := &entities.UserIdentity{
			ID:             idutil.NewID(),
			UserID:         existingUser.ID,
			Provider:       googleProvider,
			ProviderUserID: googleUserInfo.Sub,
		}
		err = userIdentityRepo.Create(ctx, userIdentity)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to create user identity", "error", err)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		return existingUser, nil
	}

	// User does not exist, check if signup is enabled
	if !projectSetting.IsSignupEnabled {
		log.WithContext(ctx).Errorw("Unable to continue signup with google oauth, signup is disabled for project", "project_id", project.ID)
		return nil, errors.ErrUnableToProcessSignup.WithDebugMessage("Signup not enabled for project")
	}

	if projectSetting.DefaultSignupRoleID == nil {
		log.WithContext(ctx).Errorw("Unable to continue signup with google oauth, default signup role not set for project", "project_id", project.ID)
		return nil, errors.ErrUnableToProcessSignup.WithDebugMessage("Default signup role not set for project")
	}

	// Create new user
	var account *entities.Account
	if project.IsSystem {
		// Create new account for system project
		account = &entities.Account{
			ID:       idutil.NewID(),
			Name:     googleUserInfo.Name,
			IsActive: true,
			IsSystem: false,
		}
		accountRepo := registry.AccountRepository()
		err = accountRepo.Create(ctx, account)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to create account", "error", err)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
	} else {
		// Use project's account
		accountRepo := registry.AccountRepository()
		account, err = accountRepo.FindByID(ctx, project.AccountID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to find project account", "account_id", project.AccountID, "error", err)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		if account == nil {
			log.WithContext(ctx).Errorw("Project account not found", "account_id", project.AccountID)
			return nil, pkgerrors.ErrSystemError
		}
	}

	// Create user
	user := &entities.User{
		ID:          idutil.NewID(),
		AccountID:   account.ID,
		Email:       &googleUserInfo.Email,
		DisplayName: googleUserInfo.Name,
		AvatarURL:   &googleUserInfo.Picture,
		IsActive:    true,
	}

	if googleUserInfo.EmailVerified {
		now := time.Now()
		user.EmailVerifiedAt = &now
	}

	err = userRepo.Create(ctx, user)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to create user", "error", err)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}

	// Create user project
	userProjectRepo := registry.UserProjectRepository()
	userProject := &entities.UserProject{
		ID:        idutil.NewID(),
		UserID:    user.ID,
		ProjectID: project.ID,
		IsActive:  true,
	}
	err = userProjectRepo.Create(ctx, userProject)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to create user project", "error", err)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}

	// Create user identity
	userIdentity := &entities.UserIdentity{
		ID:             idutil.NewID(),
		UserID:         user.ID,
		Provider:       googleProvider,
		ProviderUserID: googleUserInfo.Sub,
	}
	err = userIdentityRepo.Create(ctx, userIdentity)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to create user identity", "error", err)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}

	// Assign default role
	userRole := &entities.UserRole{
		UserProjectID: userProject.ID,
		RoleID:        *projectSetting.DefaultSignupRoleID,
	}
	userRoleRepo := registry.UserRoleRepository()
	err = userRoleRepo.Create(ctx, userRole)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to assign role", "error", err)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}

	// If project account is not a system account, create member record
	if !account.IsSystem {
		member := &entities.Member{
			ID:        idutil.NewID(),
			AccountID: account.ID,
			UserID:    user.ID,
			IsAdmin:   true, // First user is admin by default
		}
		memberRepo := registry.MemberRepository()
		err = memberRepo.Create(ctx, member)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to create member", "error", err)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
	}

	return user, nil
}

func (s *authorizeService) validateGoogleOAuthConnection(ctx context.Context, project *entities.Project) (*oauth2.Config, error) {
	provider := constants.OAuthProviderGoogle
	oauthConn, err := s.registry.OAuthConnectionRepository().FindByProjectIDAndProvider(ctx, project.ID, provider)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to find Google OAuth connection", "project_id", project.ID, "error", err)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}
	if oauthConn == nil {
		log.WithContext(ctx).Errorw("Google OAuth not configured for project", "project_id", project.ID)
		return nil, errors.ErrProviderOAuthConnectionNotFound(provider)
	}
	if !oauthConn.Enabled {
		log.WithContext(ctx).Errorw("Google OAuth is disabled for project", "project_id", project.ID)
		return nil, errors.ErrProviderOAuthConnectionDisabled(provider)
	}

	googleOAuthConfig := &oauth2.Config{
		RedirectURL: s.defaultConfig.BaseURL + "/oauth/google/callback",
		Endpoint:    google.Endpoint,
	}

	if oauthConn.CredentialType == constants.OAuthCredentialTypeCustom {
		clientSecret, err := s.decryptOAuthClientSecret(ctx, *oauthConn.ClientSecretEncrypted)
		if err != nil {
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		googleOAuthConfig.ClientID = *oauthConn.ClientID
		googleOAuthConfig.ClientSecret = clientSecret
		googleOAuthConfig.Scopes = strings.Fields(*oauthConn.Scopes)
	} else {
		// If default credential type, use the system project's Google OAuth config
		systemProject, err := s.registry.ProjectRepository().FindSystem(ctx)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to find system project", "error", err)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		if systemProject == nil { // Should never happen
			log.WithContext(ctx).Errorw("System project not found")
			return nil, pkgerrors.ErrSystemError.WithDebugMessage("System project not found")
		}
		defaultOauthConn, err := s.registry.OAuthConnectionRepository().FindByProjectIDAndProvider(ctx, systemProject.ID, constants.OAuthProviderGoogle)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to find Google OAuth connection for system project", "error", err)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		if defaultOauthConn == nil {
			log.WithContext(ctx).Errorw("Google OAuth not configured for system project")
			return nil, errors.ErrProviderOAuthConnectionNotFound(provider)
		}
		if !defaultOauthConn.Enabled {
			log.WithContext(ctx).Errorw("Google OAuth is disabled for system project")
			return nil, errors.ErrProviderOAuthConnectionDisabled(provider)
		}
		clientSecret, err := s.decryptOAuthClientSecret(ctx, *defaultOauthConn.ClientSecretEncrypted)
		if err != nil {
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		googleOAuthConfig.ClientID = *defaultOauthConn.ClientID
		googleOAuthConfig.ClientSecret = clientSecret
		googleOAuthConfig.Scopes = strings.Fields(*defaultOauthConn.Scopes)
	}
	return googleOAuthConfig, nil
}

func (s *authorizeService) decryptOAuthClientSecret(ctx context.Context, encrypted string) (string, error) {
	purpose := constants.KeyPurposeOAuthClientSecret
	derivedKey, err := encryptionutil.DeriveKey([]byte(s.defaultConfig.EncryptionMasterKey), purpose)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to derive key for client secret encryption", "error", err)
		return "", pkgerrors.ErrSystemError.WithError(err)
	}
	decrypted, err := encryptionutil.DecryptAES(encrypted, derivedKey, purpose)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to decrypt client secret", "error", err)
		return "", pkgerrors.ErrSystemError.WithError(err)
	}
	return decrypted, nil
}

func defaultValidateGoogleIDToken(ctx context.Context, rawIDToken, clientID string) (*models.GoogleUserInfo, error) {
	return validateGoogleIDTokenWithIssuer(ctx, rawIDToken, clientID, "https://accounts.google.com")
}

// validateGoogleIDTokenWithIssuer validates the Google ID token and extracts user information
func validateGoogleIDTokenWithIssuer(ctx context.Context, rawIDToken, clientID, issuerURL string) (*models.GoogleUserInfo, error) {
	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		return nil, errors.ErrGoogleIDTokenInvalid.WithError(err)
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: clientID,
	})

	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, errors.ErrGoogleIDTokenInvalid.WithError(err)
	}

	// Extract claims
	var userInfo models.GoogleUserInfo
	err = idToken.Claims(&userInfo)
	if err != nil {
		return nil, errors.ErrGoogleIDTokenInvalid.WithError(err)
	}

	return &userInfo, nil
}
