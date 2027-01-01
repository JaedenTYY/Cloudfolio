package service

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// ErrWeakPassword is returned for new accounts and changed passwords.
var ErrWeakPassword = errors.New("weak_password")

var predictable = regexp.MustCompile(`^(password|passw0rd|qwerty|qwertyuiop|letmein|welcome|cloudfolio|iloveyou|admin|abc123|1234567890|0123456789|abcdefghijklmnopqrstuvwxyz)+[0-9!@#$%^&*._-]*$`)

// Apply the policy to new passwords, never at sign-in. Hash the original, untrimmed
// password so spaces and Unicode remain significant at login.
func weakPassword(password, email string) bool {
	passwordTrimmed := strings.TrimSpace(password)
	if len(password) > 256 || utf8.RuneCountInString(passwordTrimmed) < 8 {
		return true
	}
	value := strings.ToLower(passwordTrimmed)
	distinct := make(map[rune]bool)
	for _, char := range value {
		distinct[char] = true
	}
	// An interior copy in the doubled string means the whole password is a repeated pattern.
	repeated := strings.Contains((value + value)[1:len(value)*2-1], value)
	return len(distinct) < 4 || value == email || predictable.MatchString(value) || repeated
}
