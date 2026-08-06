package catalog

import (
	"fmt"

	"github.com/opentsc/omyaipc/internal/schema"
)

func Load[T schema.Source](source T) (Catalog, error) {
	data, err := schema.ReadSource(source)
	if err != nil {
		return Catalog{}, fmt.Errorf("load catalog: %w", err)
	}
	return Parse(data)
}

func Parse(data []byte) (Catalog, error) {
	var catalog Catalog
	if err := schema.Decode(data, &catalog); err != nil {
		return Catalog{}, fmt.Errorf("parse catalog: %w", err)
	}
	for index := range catalog.Members {
		if catalog.Members[index].DisplayName == "" {
			catalog.Members[index].DisplayName = catalog.Members[index].Name
		}
	}
	if err := catalog.validate(); err != nil {
		return Catalog{}, fmt.Errorf("validate catalog: %w", err)
	}
	return catalog, nil
}

func Validate(catalog Catalog) error { return catalog.validate() }

func (catalog Catalog) validate() error {
	if err := schema.ValidateSchemaVersion(catalog.SchemaVersion, "schema_version"); err != nil {
		return err
	}
	if catalog.Kind != "" && catalog.Kind != "catalog" {
		return schema.Reject("kind", "document kind does not match catalog loader")
	}
	if len(catalog.Members) != len(FrozenMemberIDs) {
		return schema.Reject("members", "catalog must contain exactly the frozen ten members")
	}
	seen := make(map[MemberID]struct{}, len(catalog.Members))
	for index, member := range catalog.Members {
		field := fmt.Sprintf("members[%d]", index)
		if member.ID != FrozenMemberIDs[index] {
			return schema.Reject(field+".id", "catalog member order or id differs from frozen contract")
		}
		if err := schema.ValidateMemberID(member.ID, field+".id"); err != nil {
			return err
		}
		if _, duplicate := seen[member.ID]; duplicate {
			return schema.Reject(field+".id", "duplicate member id")
		}
		seen[member.ID] = struct{}{}
		if member.DisplayName == "" && member.Name == "" {
			return schema.Reject(field+".display_name", "display name is required")
		}
		if err := member.Capabilities.validate(field + ".capabilities"); err != nil {
			return err
		}
		if err := member.Provenance.validate(field + ".provenance"); err != nil {
			return err
		}
	}
	return nil
}
