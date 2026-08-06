package catalog

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRequiresExactlyTheFrozenCatalog(t *testing.T) {
	catalog, err := Load([]byte(validCatalogJSON(t)))
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	if len(catalog.Members) != len(FrozenMemberIDs) {
		t.Fatalf("member count = %d, want %d", len(catalog.Members), len(FrozenMemberIDs))
	}
	for index, want := range FrozenMemberIDs {
		if catalog.Members[index].ID != want {
			t.Fatalf("member[%d].id = %q, want %q", index, catalog.Members[index].ID, want)
		}
	}
}

func TestLoadRejectsCatalogViolations(t *testing.T) {
	secret := "sk-" + "live-12345678901234567890"
	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{
			name: "unknown field",
			mutate: func(document map[string]any) {
				document["unexpected"] = true
			},
		},
		{
			name: "duplicate member id",
			mutate: func(document map[string]any) {
				members := document["members"].([]any)
				members[1] = members[0]
			},
		},
		{
			name: "unsupported schema version",
			mutate: func(document map[string]any) {
				document["schema_version"] = float64(2)
			},
		},
		{
			name: "weakened trust",
			mutate: func(document map[string]any) {
				members := document["members"].([]any)
				provenance := members[0].(map[string]any)["provenance"].(map[string]any)
				provenance["trust"] = "allow-all"
			},
		},
		{
			name: "raw secret",
			mutate: func(document map[string]any) {
				members := document["members"].([]any)
				provenance := members[0].(map[string]any)["provenance"].(map[string]any)
				provenance["ref"] = secret
			},
		},
		{
			name: "private provenance path",
			mutate: func(document map[string]any) {
				members := document["members"].([]any)
				provenance := members[0].(map[string]any)["provenance"].(map[string]any)
				provenance["ref"] = "file:///example/private-state"
			},
		},
		{
			name: "weak provenance digest",
			mutate: func(document map[string]any) {
				members := document["members"].([]any)
				provenance := members[0].(map[string]any)["provenance"].(map[string]any)
				provenance["digest"] = "sha256:short"
			},
		},
		{
			name: "trivial https provenance ref",
			mutate: func(document map[string]any) {
				members := document["members"].([]any)
				provenance := members[0].(map[string]any)["provenance"].(map[string]any)
				provenance["ref"] = "https://"
			},
		},
		{
			name: "trivial builtin provenance ref",
			mutate: func(document map[string]any) {
				members := document["members"].([]any)
				provenance := members[0].(map[string]any)["provenance"].(map[string]any)
				provenance["ref"] = "builtin:"
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var document map[string]any
			if err := json.Unmarshal([]byte(validCatalogJSON(t)), &document); err != nil {
				t.Fatal(err)
			}
			test.mutate(document)
			body, err := json.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Load(body); err == nil {
				t.Fatalf("expected %s to be rejected", test.name)
			}
		})
	}
}

func TestLoadAcceptsSecretReferencesAndCapabilityValues(t *testing.T) {
	catalog, err := Load([]byte(validCatalogJSON(t)))
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	if !catalog.Members[0].Capabilities.Observe || !catalog.Members[0].Capabilities.Plan {
		t.Fatalf("capabilities = %#v, want observe and plan", catalog.Members[0].Capabilities)
	}
	if catalog.Members[0].Provenance.Ref != "builtin:opencode" {
		t.Fatalf("provenance ref = %q, want builtin:opencode", catalog.Members[0].Provenance.Ref)
	}
}

func TestLoadParsesCatalogFixture(t *testing.T) {
	path := filepath.Join("..", "..", "fixtures", "schema", "catalog.json")
	catalog, err := Load(path)
	if err != nil {
		t.Fatalf("load catalog fixture: %v", err)
	}
	if len(catalog.Members) != len(FrozenMemberIDs) {
		t.Fatalf("fixture members = %d, want %d", len(catalog.Members), len(FrozenMemberIDs))
	}
}

func validCatalogJSON(t *testing.T) string {
	t.Helper()
	members := make([]map[string]any, 0, len(FrozenMemberIDs))
	for _, id := range FrozenMemberIDs {
		members = append(members, map[string]any{
			"id":           id,
			"display_name": id,
			"capabilities": map[string]any{
				"observe": true,
				"plan":    true,
			},
			"provenance": map[string]any{
				"source": "bundled",
				"ref":    "builtin:" + id,
				"digest": "sha256:" + strings.Repeat("a", 64),
				"trust":  "reference-only",
			},
		})
	}
	document := map[string]any{
		"schema_version": 1,
		"members":        members,
	}
	body, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
