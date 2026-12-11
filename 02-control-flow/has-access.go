package controlflow

func HasAccess(perms map[string]bool, user string) bool {
	if allowed, ok := perms[user]; ok {
		return allowed
	}
	return false
}
