package config

import (
	"strings"
	"testing"
)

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
