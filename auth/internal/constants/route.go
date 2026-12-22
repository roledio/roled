package constants

const (
	RouteGetCurrentTokenDetails   = "get_current_token_details"
	RouteGetCurrentAccountDetails = "get_current_account_details"
	RouteGetCurrentUserDetails    = "get_current_user_details"
	RouteUpdateCurrentUser        = "update_current_user"

	RouteGetAccountDetails = "get_account_details"
	RouteGetAccounts       = "get_accounts"
	RouteUpdateAccounts    = "update_accounts"
	RouteDeleteAccounts    = "delete_accounts"

	RouteGetMembers       = "get_members"
	RouteGetMemberDetails = "get_member_details"
	RouteCreateMembers    = "create_members"
	RouteUpdateMembers    = "update_members"
	RouteDeleteMembers    = "delete_members"

	RouteUploadFiles = "upload_files"

	RouteGetProjects       = "get_projects"
	RouteGetProjectDetails = "get_project_details"
	RouteGetProjectByCode  = "get_project_by_code"
	RouteCreateProjects    = "create_projects"
	RouteUpdateProjects    = "update_projects"
	RouteDeleteProjects    = "delete_projects"

	RouteGetOAuthConnections   = "get_project_oauth_connections"
	RouteGetOAuthConnection    = "get_project_oauth_connection"
	RouteCreateOAuthConnection = "create_project_oauth_connection"
	RouteUpdateOAuthConnection = "update_project_oauth_connection"
	RouteDeleteOAuthConnection = "delete_project_oauth_connection"

	RouteGetProjectBranding    = "get_project_branding"
	RouteUpdateProjectBranding = "update_project_branding"

	RouteGetProjectSettings    = "get_project_settings"
	RouteUpdateProjectSettings = "update_project_settings"

	RouteUpdateProjectSignupRole = "update_project_signup_role"

	RouteGetProjectClients       = "get_project_clients"
	RouteGetProjectClientDetails = "get_project_client_details"
	RouteGetProjectClientByCode  = "get_project_client_by_code"
	RouteCreateProjectClients    = "create_project_clients"
	RouteUpdateProjectClients    = "update_project_clients"
	RouteDeleteProjectClients    = "delete_project_clients"

	RouteGetProjectResources       = "get_project_resources"
	RouteGetProjectResourceDetails = "get_project_resource_details"
	RouteCreateProjectResources    = "create_project_resources"
	RouteUpdateProjectResources    = "update_project_resources"
	RouteDeleteProjectResources    = "delete_project_resources"

	RouteGetProjectPermissions = "get_project_permissions"

	RouteGetProjectRoles       = "get_project_roles"
	RouteGetProjectRoleDetails = "get_project_role_details"
	RouteCreateProjectRoles    = "create_project_roles"
	RouteUpdateProjectRoles    = "update_project_roles"
	RouteDeleteProjectRoles    = "delete_project_roles"

	RouteGetProjectUsers               = "get_project_users"
	RouteGetProjectUserDetails         = "get_project_user_details"
	RouteGetProjectExternalUserDetails = "get_project_external_user_details"
	RouteCreateProjectUsers            = "create_project_users"
	RouteUpdateProjectUsers            = "update_project_users"
	RouteDeleteProjectUsers            = "delete_project_users"
	RouteInviteProjectUser             = "invite_project_user"

	RouteResendVerificationEmail = "resend_verification_email"
	RouteRequestPasswordReset    = "request_password_reset"

	RouteGetUsers       = "get_users"
	RouteGetUserDetails = "get_user_details"
	RouteCreateUsers    = "create_users"
	RouteUpdateUsers    = "update_users"
	RouteDeleteUsers    = "delete_users"
)
