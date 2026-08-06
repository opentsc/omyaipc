package catalog

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/opentsc/omyaipc/internal/schema"
)

const CurrentSchemaVersion = 1

const CatalogSchemaVersion = CurrentSchemaVersion

type MemberID = schema.MemberID
type Trust = schema.Trust

var FrozenMemberIDs = schema.FrozenMemberIDs

type Catalog struct {
	SchemaVersion int             `json:"schema_version"`
	Kind          string          `json:"kind,omitempty"`
	Members       []CatalogMember `json:"members"`
}

type CatalogMember struct {
	ID           MemberID     `json:"id"`
	DisplayName  string       `json:"display_name"`
	Name         string       `json:"name,omitempty"`
	Capabilities Capabilities `json:"capabilities"`
	Provenance   Provenance   `json:"provenance"`
}

type Member = CatalogMember

type Capabilities struct {
	Observe   bool `json:"observe"`
	Plan      bool `json:"plan"`
	Install   bool `json:"install"`
	Upgrade   bool `json:"upgrade"`
	Uninstall bool `json:"uninstall"`
	Configure bool `json:"configure"`
	present   bool
}

func (capabilities *Capabilities) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return schema.Reject("capabilities", "capabilities are required")
	}
	if trimmed[0] == '[' {
		var names []string
		if err := schema.Decode(trimmed, &names); err != nil {
			return fmt.Errorf("decode capabilities: %w", err)
		}
		if err := schema.ValidateCapabilities(names, "capabilities"); err != nil {
			return err
		}
		for _, name := range names {
			switch name {
			case "observe":
				capabilities.Observe = true
			case "plan":
				capabilities.Plan = true
			case "install":
				capabilities.Install = true
			case "upgrade":
				capabilities.Upgrade = true
			case "uninstall":
				capabilities.Uninstall = true
			case "configure":
				capabilities.Configure = true
			}
		}
		capabilities.present = true
		return nil
	}
	var wire struct {
		Observe   bool `json:"observe"`
		Plan      bool `json:"plan"`
		Install   bool `json:"install"`
		Upgrade   bool `json:"upgrade"`
		Uninstall bool `json:"uninstall"`
		Configure bool `json:"configure"`
	}
	if err := schema.Decode(trimmed, &wire); err != nil {
		return fmt.Errorf("decode capability object: %w", err)
	}
	*capabilities = Capabilities{
		Observe:   wire.Observe,
		Plan:      wire.Plan,
		Install:   wire.Install,
		Upgrade:   wire.Upgrade,
		Uninstall: wire.Uninstall,
		Configure: wire.Configure,
		present:   true,
	}
	return nil
}

type Provenance struct {
	Source  string `json:"source"`
	Ref     string `json:"ref"`
	Digest  string `json:"digest"`
	Trust   Trust  `json:"trust"`
	Version string `json:"version,omitempty"`
}

var provenanceDigestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (provenance Provenance) validate(field string) error {
	if provenance.Source != "bundled" && provenance.Source != "official" && provenance.Source != "reference" {
		return schema.Reject(field+".source", "provenance source is not allowed")
	}
	if !isPublicReference(provenance.Ref) {
		return schema.Reject(field+".ref", "provenance reference must include a non-empty public target")
	}
	if !strings.HasPrefix(provenance.Digest, "sha256:") || !provenanceDigestPattern.MatchString(strings.TrimPrefix(provenance.Digest, "sha256:")) {
		return schema.Reject(field+".digest", "provenance digest must use sha256:<value>")
	}
	if provenance.Version != "" && strings.ContainsAny(provenance.Version, " /\\\r\n") {
		return schema.Reject(field+".version", "provenance version is unsafe")
	}
	return schema.ValidateTrust(provenance.Trust, field+".trust", true)
}

func isPublicReference(reference string) bool {
	if reference == "" || strings.ContainsAny(reference, "\r\n\\") || strings.Contains(reference, "..") {
		return false
	}
	if strings.HasPrefix(reference, "/") || strings.HasPrefix(reference, "~") || strings.HasPrefix(reference, "file:") {
		return false
	}
	for _, prefix := range []string{"builtin:", "reference:", "https://"} {
		if strings.HasPrefix(reference, prefix) {
			target := strings.TrimPrefix(reference, prefix)
			return target != "" && !strings.HasPrefix(target, "/") && !strings.ContainsAny(target, " \t")
		}
	}
	return false
}

func (capabilities Capabilities) validate(field string) error {
	if !capabilities.present {
		return schema.Reject(field, "capabilities are required")
	}
	if !capabilities.Observe && !capabilities.Plan && !capabilities.Install && !capabilities.Upgrade && !capabilities.Uninstall && !capabilities.Configure {
		return schema.Reject(field, "at least one capability is required")
	}
	return nil
}
