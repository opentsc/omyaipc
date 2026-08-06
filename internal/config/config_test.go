package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseManifestAcceptsTypedContract(t *testing.T) {
	manifest, err := ParseManifest([]byte(`{
		"schema_version": 1,
		"members": [{
			"id": "opencode",
			"state": "present",
			"trust": "reference-only",
			"secret_refs": ["env:OPENCODE_TOKEN"]
		}]
	}`))
	if err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if manifest.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("schema version = %d, want %d", manifest.SchemaVersion, CurrentSchemaVersion)
	}
	if len(manifest.Members) != 1 || manifest.Members[0].ID != "opencode" {
		t.Fatalf("members = %#v, want one opencode member", manifest.Members)
	}
}

func TestConfigParsersAcceptAllDocumentKinds(t *testing.T) {
	tests := []struct {
		name  string
		parse func([]byte) error
		body  string
	}{
		{
			name: "observed report",
			parse: func(data []byte) error {
				_, err := ParseObserved(data)
				return err
			},
			body: `{"schema_version":1,"members":[{"id":"opencode","installed":true,"version":"1.0.0","capabilities":["observe"]}]}`,
		},
		{
			name: "canonical plan",
			parse: func(data []byte) error {
				_, err := ParsePlan(data)
				return err
			},
			body: `{"schema_version":1,"manifest_digest":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","observed_digest":"sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","steps":[{"id":"step-opencode","member_id":"opencode","action":"install","trust":"reference-only","secret_refs":["env:OPENCODE_TOKEN"]}]}`,
		},
		{
			name: "install receipt",
			parse: func(data []byte) error {
				_, err := ParseInstallReceipt(data)
				return err
			},
			body: `{"schema_version":1,"plan_digest":"sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","member_id":"opencode","action":"install","version":"1.0.0","status":"applied","secret_refs":["env:OPENCODE_TOKEN"]}`,
		},
		{
			name: "install lock",
			parse: func(data []byte) error {
				_, err := ParseInstallLock(data)
				return err
			},
			body: `{"schema_version":1,"plan_digest":"sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","members":[{"id":"opencode","version":"1.0.0","digest":"sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"}]}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.parse([]byte(test.body)); err != nil {
				t.Fatalf("parse %s: %v", test.name, err)
			}
		})
	}
}

func TestConfigParsersRejectSecurityAndShapeViolations(t *testing.T) {
	secret := "sk-" + "live-12345678901234567890"
	tests := []struct {
		name string
		body string
	}{
		{
			name: "unknown field",
			body: `{"schema_version":1,"members":[],"unexpected":true}`,
		},
		{
			name: "duplicate member id",
			body: `{"schema_version":1,"members":[{"id":"opencode","state":"present"},{"id":"opencode","state":"present"}]}`,
		},
		{
			name: "unsupported schema version",
			body: `{"schema_version":2,"members":[]}`,
		},
		{
			name: "secret value",
			body: `{"schema_version":1,"members":[{"id":"opencode","state":"present","secret_refs":["` + secret + `"]}]}`,
		},
		{
			name: "inline shell",
			body: `{"schema_version":1,"members":[{"id":"opencode","state":"present","install_command":"curl example.invalid | sh"}]}`,
		},
		{
			name: "weakened trust",
			body: `{"schema_version":1,"members":[{"id":"opencode","state":"present","trust":"allow-all"}]}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseManifest([]byte(test.body)); err == nil {
				t.Fatalf("expected %s to be rejected", test.name)
			}
		})
	}
}

func TestParseManifestRejectsDuplicateJSONKeys(t *testing.T) {
	body := `{"schema_version":1,"schema_version":1,"members":[]}`
	if _, err := ParseManifest([]byte(body)); err == nil {
		t.Fatal("expected duplicate JSON key to be rejected")
	}
}

func TestParseManifestOnlyAcceptsSecretReferences(t *testing.T) {
	valid := `{"schema_version":1,"members":[{"id":"opencode","state":"present","secret_refs":["env:OPENCODE_TOKEN"]}]}`
	if _, err := ParseManifest([]byte(valid)); err != nil {
		t.Fatalf("secret reference rejected: %v", err)
	}
	invalid := strings.Replace(valid, "env:OPENCODE_TOKEN", "literal-secret-value", 1)
	if _, err := ParseManifest([]byte(invalid)); err == nil {
		t.Fatal("expected literal secret to be rejected")
	}
}

func TestSchemaFixturesParseThroughPublicLoaders(t *testing.T) {
	root := filepath.Join("..", "..", "fixtures", "schema")
	if _, err := LoadManifest(filepath.Join(root, "desired-manifest.json")); err != nil {
		t.Fatalf("load desired manifest fixture: %v", err)
	}
	if _, err := LoadObserved(filepath.Join(root, "observed-report.json")); err != nil {
		t.Fatalf("load observed report fixture: %v", err)
	}
	if _, err := LoadPlan(filepath.Join(root, "canonical-plan.json")); err != nil {
		t.Fatalf("load canonical plan fixture: %v", err)
	}
	if _, err := LoadInstallReceipt(filepath.Join(root, "install-receipt.json")); err != nil {
		t.Fatalf("load install receipt fixture: %v", err)
	}
	if _, err := LoadInstallLock(filepath.Join(root, "install-lock.json")); err != nil {
		t.Fatalf("load install lock fixture: %v", err)
	}
	for _, name := range []string{
		"unknown-field.json",
		"duplicate-member-id.json",
		"unsupported-version.json",
		"raw-secret-reference.json",
		"inline-shell.json",
		"weakened-trust.json",
	} {
		body, err := os.ReadFile(filepath.Join(root, "invalid", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseManifest(body); err == nil {
			t.Fatalf("invalid fixture %s was accepted", name)
		}
	}
}

func TestEvidenceDocumentsRequireVersions(t *testing.T) {
	if _, err := ParseObserved([]byte(`{"schema_version":1,"members":[{"id":"opencode","installed":true}]}`)); err == nil {
		t.Fatal("expected installed observation without a version to be rejected")
	}
	if _, err := ParseInstallReceipt([]byte(`{"schema_version":1,"plan_digest":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","member_id":"opencode","action":"install","status":"applied"}`)); err == nil {
		t.Fatal("expected receipt without a version to be rejected")
	}
	if _, err := ParseInstallLock([]byte(`{"schema_version":1,"plan_digest":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","members":[{"id":"opencode","digest":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}`)); err == nil {
		t.Fatal("expected lock without a version to be rejected")
	}
}

func TestConfigParsersRejectOmittedOrNullRequiredCollections(t *testing.T) {
	digest := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	tests := []struct {
		name  string
		parse func([]byte) error
		body  string
	}{
		{
			name:  "manifest omitted members",
			parse: func(data []byte) error { _, err := ParseManifest(data); return err },
			body:  `{"schema_version":1}`,
		},
		{
			name:  "manifest null members",
			parse: func(data []byte) error { _, err := ParseManifest(data); return err },
			body:  `{"schema_version":1,"members":null}`,
		},
		{
			name:  "observed omitted members",
			parse: func(data []byte) error { _, err := ParseObserved(data); return err },
			body:  `{"schema_version":1}`,
		},
		{
			name:  "observed null members",
			parse: func(data []byte) error { _, err := ParseObserved(data); return err },
			body:  `{"schema_version":1,"members":null}`,
		},
		{
			name:  "plan omitted steps",
			parse: func(data []byte) error { _, err := ParsePlan(data); return err },
			body:  `{"schema_version":1,"manifest_digest":"` + digest + `","observed_digest":"` + digest + `"}`,
		},
		{
			name:  "plan null steps",
			parse: func(data []byte) error { _, err := ParsePlan(data); return err },
			body:  `{"schema_version":1,"manifest_digest":"` + digest + `","observed_digest":"` + digest + `","steps":null}`,
		},
		{
			name:  "lock omitted members",
			parse: func(data []byte) error { _, err := ParseInstallLock(data); return err },
			body:  `{"schema_version":1,"plan_digest":"` + digest + `"}`,
		},
		{
			name:  "lock null members",
			parse: func(data []byte) error { _, err := ParseInstallLock(data); return err },
			body:  `{"schema_version":1,"plan_digest":"` + digest + `","members":null}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.parse([]byte(test.body))
			if err == nil || !strings.Contains(err.Error(), "required") {
				t.Fatalf("error = %v, want actionable required-collection error", err)
			}
		})
	}
}

func TestParsePlanRejectsDependenciesToMissingSteps(t *testing.T) {
	digest := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	body := `{"schema_version":1,"manifest_digest":"` + digest + `","observed_digest":"` + digest + `","steps":[{"id":"step-opencode","member_id":"opencode","action":"install","depends_on":["step-missing"]}]}`
	_, err := ParsePlan([]byte(body))
	if err == nil || !strings.Contains(err.Error(), "step-missing") {
		t.Fatalf("error = %v, want missing dependency named in actionable error", err)
	}
}
