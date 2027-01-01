package discovery

import (
	"strings"
	"testing"
)

func TestParseMetadataRejectsInvalidMachineIDs(t *testing.T) {
	cases := []string{
		`{"name":"x","id":"Wiki"}`,
		`{"name":"x","id":"wiki:east"}`,
		`{"name":"x","id":"wiki..east"}`,
		`{"name":"x","provides":["Object-Store"]}`,
		`{"name":"x","provides":["object:store"]}`,
		`{"name":"x","provides":["object..store"]}`,
		`{"name":"x","provides":["object-store-"]}`,
		`{"name":"x","requires":["OBJECT"]}`,
		`{"name":"x","roles":[{"roleId":"Admin","name":"Admin","permissions":[]}]}`,
		`{"name":"x","roles":[{"roleId":"admin:ops","name":"Admin","permissions":[]}]}`,
		`{"name":"x","roles":[{"roleId":"admin..ops","name":"Admin","permissions":[]}]}`,
		`{"name":"x","roles":[{"roleId":"` + strings.Repeat("a", 64) + `","name":"Admin","permissions":[]}]}`,
	}
	for _, raw := range cases {
		if _, err := ParseMetadata([]byte(raw)); err == nil {
			t.Fatalf("expected reject %s", raw)
		}
	}
}

func TestParseMetadataAcceptsValidMachineIDs(t *testing.T) {
	ok63 := "a" + strings.Repeat("b", 62)
	raw := `{"name":"x","id":"wiki","provides":["object-store","` + ok63 + `"],"requires":["user-context"],"roles":[{"roleId":"api-user","name":"API User","permissions":[]}]}`
	meta, err := ParseMetadata([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if meta.ID != "wiki" || len(meta.Roles) != 1 || meta.Roles[0].RoleID != "api-user" {
		t.Fatalf("parsed=%+v", meta)
	}
}
