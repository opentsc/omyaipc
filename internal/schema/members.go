package schema

import "strings"

type MemberID string

var FrozenMemberIDs = [...]MemberID{
	"opencode",
	"claude",
	"codex",
	"paperclip",
	"workbuddy",
	"ulw",
	"pi",
	"ollama",
	"comfyui",
	"paseo",
}

type Trust string

const (
	TrustReferenceOnly Trust = "reference-only"
	TrustVerified      Trust = "verified"
)

var capabilityNames = map[string]struct{}{
	"observe":   {},
	"plan":      {},
	"install":   {},
	"upgrade":   {},
	"uninstall": {},
	"configure": {},
}

func IsFrozenMemberID(id MemberID) bool {
	for _, frozen := range FrozenMemberIDs {
		if id == frozen {
			return true
		}
	}
	return false
}

func ValidateMemberID(id MemberID, field string) error {
	if !IsFrozenMemberID(id) {
		return Reject(field, "member id is outside the frozen ten-member catalog")
	}
	return nil
}

func ValidateSchemaVersion(version int, field string) error {
	if version != 1 {
		return Reject(field, "unsupported schema version")
	}
	return nil
}

func ValidateTrust(trust Trust, field string, required bool) error {
	if trust == "" {
		if required {
			return Reject(field, "trust is required")
		}
		return nil
	}
	switch trust {
	case TrustReferenceOnly, TrustVerified:
		return nil
	case "allow-all", "admin", "trusted", "unsafe", "unrestricted", "untrusted":
		return Reject(field, "trust weakening is forbidden")
	default:
		return Reject(field, "unknown trust level")
	}
}

func ValidateCapabilities(capabilities []string, field string) error {
	seen := make(map[string]struct{}, len(capabilities))
	for _, capability := range capabilities {
		if _, ok := capabilityNames[capability]; !ok {
			return Reject(field, "unknown capability")
		}
		if _, duplicate := seen[capability]; duplicate {
			return Reject(field, "duplicate capability")
		}
		seen[capability] = struct{}{}
	}
	return nil
}

func ValidateSecretReferences(references []string, field string) error {
	for _, reference := range references {
		if !isSecretReference(reference) {
			return Reject(field, "secrets must be references such as env:NAME")
		}
	}
	return nil
}

func isSecretReference(reference string) bool {
	parts := strings.SplitN(reference, ":", 2)
	if len(parts) != 2 || parts[1] == "" {
		return false
	}
	switch parts[0] {
	case "env", "keychain", "secret":
	default:
		return false
	}
	for _, character := range parts[1] {
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '_' || character == '-' || character == '.' {
			continue
		}
		return false
	}
	return true
}
