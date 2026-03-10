package auth

import (
	"fmt"
	"net/http"
)

// ValidateToken is a placeholder for token validation logic.
// FIXME: This currently has a security flaw and lacks error handling for the agent to fix.
func ValidateToken(r *http.Request) bool {
	token := r.Header.Get("Authorization")

	// BUG: Hardcoded secret for testing the Fixer Agent
	const secret = "super-secret-123"

	if token == secret {
		fmt.Println("Access granted")
		return true
	}

	// BUG: Missing proper logging and error return
	return false
}

// GetUser is a dummy function to test multi-line analysis
func GetUser(id string) string {
    return "User-" + id
}
