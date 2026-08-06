package config

import (
	"regexp"
	"strings"

	"github.com/opentsc/omyaipc/internal/schema"
)

var safeTokenPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+:-]{0,127}$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func isPlanAction(action string) bool {
	switch action {
	case "observe", "configure", "install", "upgrade", "uninstall":
		return true
	default:
		return false
	}
}

func validateDependencies(dependencies []string, field string) error {
	seen := make(map[string]struct{}, len(dependencies))
	for _, dependency := range dependencies {
		if !safeTokenPattern.MatchString(dependency) {
			return schema.Reject(field, "dependency id is unsafe or empty")
		}
		if _, duplicate := seen[dependency]; duplicate {
			return schema.Reject(field, "duplicate dependency id")
		}
		seen[dependency] = struct{}{}
	}
	return nil
}

func validateDigest(digest, field string) error {
	if !strings.HasPrefix(digest, "sha256:") || !digestPattern.MatchString(strings.TrimPrefix(digest, "sha256:")) {
		return schema.Reject(field, "digest must use sha256:<value>")
	}
	return nil
}

func validateVersion(version, field string, required bool) error {
	if version == "" {
		if required {
			return schema.Reject(field, "version is required")
		}
		return nil
	}
	if !safeTokenPattern.MatchString(version) || strings.Contains(version, "/") {
		return schema.Reject(field, "version is unsafe")
	}
	return nil
}

func validateKind(kind, expected string) error {
	if kind != "" && kind != expected {
		return schema.Reject("kind", "document kind does not match loader")
	}
	return nil
}
