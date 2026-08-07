package schema

import "github.com/opentsc/omyaipc/internal/publicsafety"

func isSecretLike(value string) bool {
	return publicsafety.IsSecretLike(value)
}
