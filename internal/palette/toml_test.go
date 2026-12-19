package palette

import "testing"

func TestParseTOMLValidAndErrors(t *testing.T) {
	valid := `
# comentário inicial
[meta]
name = "Matiz" # comentário inline

[variants.dia]
bg = "#f8f4ec"
`
	sec, err := parseTOML([]byte(valid))
	if err != nil {
		t.Fatalf("parseTOML valid failed: %v", err)
	}
	if sec["meta"]["name"] != "Matiz" {
		t.Fatalf("unexpected meta.name: %q", sec["meta"]["name"])
	}
	if sec["variants.dia"]["bg"] != "#f8f4ec" {
		t.Fatalf("unexpected variants.dia.bg: %q", sec["variants.dia"]["bg"])
	}

	invalidCases := []struct {
		name string
		toml string
	}{
		{"empty_section", "[]\n"},
		{"missing_equals", "[meta]\nsem_igual\n"},
		{"unquoted_value", "[meta]\nname = Matiz\n"},
	}
	for _, tc := range invalidCases {
		if _, err := parseTOML([]byte(tc.toml)); err == nil {
			t.Errorf("%s: expected parse error, got nil", tc.name)
		}
	}
}
