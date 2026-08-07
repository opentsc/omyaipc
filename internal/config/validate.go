package config

import (
	"fmt"

	"github.com/opentsc/omyaipc/internal/schema"
)

func ValidateManifest(manifest Manifest) error { return manifest.validate() }

func ValidateObserved(report ObservedReport) error { return report.validate() }

func ValidatePlan(plan CanonicalPlan) error { return plan.validate() }

func ValidateInstallReceipt(receipt InstallReceipt) error { return receipt.validate() }

func ValidateInstallLock(lock InstallLock) error { return lock.validate() }

func (manifest Manifest) validate() error {
	if err := schema.ValidateSchemaVersion(manifest.SchemaVersion, "schema_version"); err != nil {
		return err
	}
	if err := validateKind(manifest.Kind, "desired-manifest"); err != nil {
		return err
	}
	if manifest.Members == nil {
		return schema.Reject("members", "required collection must be present and non-null")
	}
	if err := validateDesiredMembers(manifest.Members); err != nil {
		return err
	}
	return nil
}

func validateDesiredMembers(members []DesiredMember) error {
	seen := make(map[MemberID]struct{}, len(members))
	for index, member := range members {
		field := fmt.Sprintf("members[%d]", index)
		if err := schema.ValidateMemberID(member.ID, field+".id"); err != nil {
			return err
		}
		if _, duplicate := seen[member.ID]; duplicate {
			return schema.Reject(field+".id", "duplicate member id")
		}
		seen[member.ID] = struct{}{}
		state := member.State
		if member.DesiredState != "" {
			if state != "" || member.Desired != "" {
				return schema.Reject(field, "multiple desired state fields")
			}
			state = member.DesiredState
		}
		if member.Desired != "" {
			if state != "" {
				return schema.Reject(field, "multiple desired state fields")
			}
			state = member.Desired
		}
		if state != "present" && state != "absent" {
			return schema.Reject(field+".state", "desired state must be present or absent")
		}
		if err := schema.ValidateTrust(member.Trust, field+".trust", false); err != nil {
			return err
		}
		if err := schema.ValidateCapabilities(member.Capabilities, field+".capabilities"); err != nil {
			return err
		}
		if err := schema.ValidateSecretReferences(member.SecretRefs, field+".secret_refs"); err != nil {
			return err
		}
		if err := validateVersion(member.Version, field+".version", false); err != nil {
			return err
		}
	}
	return nil
}

func (report ObservedReport) validate() error {
	if err := schema.ValidateSchemaVersion(report.SchemaVersion, "schema_version"); err != nil {
		return err
	}
	if err := validateKind(report.Kind, "observed-report"); err != nil {
		return err
	}
	if report.Members == nil {
		return schema.Reject("members", "required collection must be present and non-null")
	}
	seen := make(map[MemberID]struct{}, len(report.Members))
	for index, member := range report.Members {
		field := fmt.Sprintf("members[%d]", index)
		if err := schema.ValidateMemberID(member.ID, field+".id"); err != nil {
			return err
		}
		if _, duplicate := seen[member.ID]; duplicate {
			return schema.Reject(field+".id", "duplicate member id")
		}
		seen[member.ID] = struct{}{}
		if err := schema.ValidateCapabilities(member.Capabilities, field+".capabilities"); err != nil {
			return err
		}
		if err := validateVersion(member.Version, field+".version", member.Installed); err != nil {
			return err
		}
	}
	return nil
}

func (plan CanonicalPlan) validate() error {
	if err := schema.ValidateSchemaVersion(plan.SchemaVersion, "schema_version"); err != nil {
		return err
	}
	if err := validateKind(plan.Kind, "canonical-plan"); err != nil {
		return err
	}
	if plan.Steps == nil {
		return schema.Reject("steps", "required collection must be present and non-null")
	}
	if err := validateDigest(plan.ManifestDigest, "manifest_digest"); err != nil {
		return err
	}
	if err := validateDigest(plan.ObservedDigest, "observed_digest"); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(plan.Steps))
	for index, step := range plan.Steps {
		field := fmt.Sprintf("steps[%d]", index)
		if !safeTokenPattern.MatchString(step.ID) {
			return schema.Reject(field+".id", "step id is unsafe or empty")
		}
		if _, duplicate := seen[step.ID]; duplicate {
			return schema.Reject(field+".id", "duplicate step id")
		}
		seen[step.ID] = struct{}{}
		if err := schema.ValidateMemberID(step.MemberID, field+".member_id"); err != nil {
			return err
		}
		if !isPlanAction(step.Action) {
			return schema.Reject(field+".action", "unknown plan action")
		}
		if err := schema.ValidateTrust(step.Trust, field+".trust", false); err != nil {
			return err
		}
		if err := schema.ValidateSecretReferences(step.SecretRefs, field+".secret_refs"); err != nil {
			return err
		}
		if err := validateVersion(step.Version, field+".version", false); err != nil {
			return err
		}
		if err := validateDependencies(step.DependsOn, field+".depends_on"); err != nil {
			return err
		}
	}
	for index, step := range plan.Steps {
		for _, dependency := range step.DependsOn {
			if _, exists := seen[dependency]; !exists {
				return schema.Reject(fmt.Sprintf("steps[%d].depends_on", index), fmt.Sprintf("dependency references unknown step id %q", dependency))
			}
		}
	}
	return validateDependencyCycles(plan.Steps)
}

func (receipt InstallReceipt) validate() error {
	if err := schema.ValidateSchemaVersion(receipt.SchemaVersion, "schema_version"); err != nil {
		return err
	}
	if err := validateKind(receipt.Kind, "install-receipt"); err != nil {
		return err
	}
	if err := validateDigest(receipt.PlanDigest, "plan_digest"); err != nil {
		return err
	}
	if err := schema.ValidateMemberID(receipt.MemberID, "member_id"); err != nil {
		return err
	}
	if !isPlanAction(receipt.Action) {
		return schema.Reject("action", "unknown receipt action")
	}
	if receipt.Status != "applied" && receipt.Status != "skipped" && receipt.Status != "failed" {
		return schema.Reject("status", "unknown receipt status")
	}
	if err := schema.ValidateSecretReferences(receipt.SecretRefs, "secret_refs"); err != nil {
		return err
	}
	return validateVersion(receipt.Version, "version", true)
}

func (lock InstallLock) validate() error {
	if err := schema.ValidateSchemaVersion(lock.SchemaVersion, "schema_version"); err != nil {
		return err
	}
	if err := validateKind(lock.Kind, "install-lock"); err != nil {
		return err
	}
	if lock.Members == nil {
		return schema.Reject("members", "required collection must be present and non-null")
	}
	if err := validateDigest(lock.PlanDigest, "plan_digest"); err != nil {
		return err
	}
	seen := make(map[MemberID]struct{}, len(lock.Members))
	for index, member := range lock.Members {
		field := fmt.Sprintf("members[%d]", index)
		if err := schema.ValidateMemberID(member.ID, field+".id"); err != nil {
			return err
		}
		if _, duplicate := seen[member.ID]; duplicate {
			return schema.Reject(field+".id", "duplicate member id")
		}
		seen[member.ID] = struct{}{}
		if err := validateVersion(member.Version, field+".version", true); err != nil {
			return err
		}
		if err := validateDigest(member.Digest, field+".digest"); err != nil {
			return err
		}
	}
	return nil
}
