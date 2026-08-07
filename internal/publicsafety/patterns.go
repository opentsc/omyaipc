package publicsafety

import "regexp"

var secretPatterns = [...]*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(?:sk|gh[pousr]|akia)[-_a-z0-9]{16,}\b`),
	regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/=-]{16,}\b`),
	regexp.MustCompile(`(?im)-----BEGIN [A-Z0-9][A-Z0-9 -]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)\b(?:password|passwd|secret|token|api[_-]?key)\s*[:=]\s*['"]?[a-z0-9+/._=-]{12,}`),
}

func IsSecretLike(value string) bool {
	for _, pattern := range secretPatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}
