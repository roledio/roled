package rediskeys

import "fmt"

func UserIdentityByProviderAndProviderUserID(
	provider,
	providerUserID string) string {
	return fmt.Sprintf("user_identity:provider:%s:provider_user_id:%s",
		provider, providerUserID)
}

func UserIdentityByID(id string) string {
	return "user_identity:" + id
}
