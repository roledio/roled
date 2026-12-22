package rediskeys

func UserByID(userID string) string {
	return "user:" + userID
}

func UserByIDAndAccountID(userID, accountID string) string {
	return "user:" + userID + ":account:" + accountID
}

func UserByAccountIDAndEmail(accountID, email string) string {
	return "user:account:" + accountID + ":email:" + email
}

func UserByProjectIDAndExternalUserID(projectID, externalUserID string) string {
	return "user:project:" + projectID + ":external:" + externalUserID
}
