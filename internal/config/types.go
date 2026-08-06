package config

import "github.com/opentsc/omyaipc/internal/schema"

const CurrentSchemaVersion = 1

const (
	ManifestSchemaVersion = CurrentSchemaVersion
	ObservedSchemaVersion = CurrentSchemaVersion
	PlanSchemaVersion     = CurrentSchemaVersion
	ReceiptSchemaVersion  = CurrentSchemaVersion
	LockSchemaVersion     = CurrentSchemaVersion
)

type MemberID = schema.MemberID
type Trust = schema.Trust

var FrozenMemberIDs = schema.FrozenMemberIDs

type Manifest struct {
	SchemaVersion int             `json:"schema_version"`
	Kind          string          `json:"kind,omitempty"`
	Members       []DesiredMember `json:"members"`
}

type DesiredManifest = Manifest
type ManifestInput = Manifest

type DesiredMember struct {
	ID           MemberID `json:"id"`
	State        string   `json:"state,omitempty"`
	DesiredState string   `json:"desired_state,omitempty"`
	Desired      string   `json:"desired,omitempty"`
	Version      string   `json:"version,omitempty"`
	Trust        Trust    `json:"trust,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	SecretRefs   []string `json:"secret_refs,omitempty"`
}

type ObservedReport struct {
	SchemaVersion int              `json:"schema_version"`
	Kind          string           `json:"kind,omitempty"`
	Members       []ObservedMember `json:"members"`
}

type Observed = ObservedReport

type ObservedMember struct {
	ID           MemberID `json:"id"`
	Installed    bool     `json:"installed"`
	Version      string   `json:"version,omitempty"`
	State        string   `json:"state,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type CanonicalPlan struct {
	SchemaVersion  int        `json:"schema_version"`
	Kind           string     `json:"kind,omitempty"`
	ManifestDigest string     `json:"manifest_digest"`
	ObservedDigest string     `json:"observed_digest"`
	Steps          []PlanStep `json:"steps"`
}

type Plan = CanonicalPlan

type PlanStep struct {
	ID         string   `json:"id"`
	MemberID   MemberID `json:"member_id"`
	Action     string   `json:"action"`
	Version    string   `json:"version,omitempty"`
	Trust      Trust    `json:"trust,omitempty"`
	DependsOn  []string `json:"depends_on,omitempty"`
	SecretRefs []string `json:"secret_refs,omitempty"`
}

type InstallReceipt struct {
	SchemaVersion int      `json:"schema_version"`
	Kind          string   `json:"kind,omitempty"`
	PlanDigest    string   `json:"plan_digest"`
	MemberID      MemberID `json:"member_id"`
	Action        string   `json:"action"`
	Version       string   `json:"version,omitempty"`
	Status        string   `json:"status"`
	SecretRefs    []string `json:"secret_refs,omitempty"`
}

type Receipt = InstallReceipt

type InstallLock struct {
	SchemaVersion int          `json:"schema_version"`
	Kind          string       `json:"kind,omitempty"`
	PlanDigest    string       `json:"plan_digest"`
	Members       []LockMember `json:"members"`
}

type Lock = InstallLock

type LockMember struct {
	ID      MemberID `json:"id"`
	Version string   `json:"version"`
	Digest  string   `json:"digest"`
}
