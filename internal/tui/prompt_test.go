package tui

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestPrompterConfirm(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		defaultYes bool
		want       bool
	}{
		{"empty_default_yes", "\n", true, true},
		{"empty_default_no", "\n", false, false},
		{"yes_sim", "sim\n", false, true},
		{"no_nao", "não\n", true, false},
		{"retry_then_yes", "talvez\ns\n", false, true},
	}

	for _, tc := range tests {
		var out bytes.Buffer
		p := NewPrompter(strings.NewReader(tc.input), &out)
		got, err := p.Confirm("Confirma?", tc.defaultYes)
		if err != nil {
			t.Fatalf("%s: unexpected err: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestPrompterFloatAndText(t *testing.T) {
	var out bytes.Buffer
	p := NewPrompter(strings.NewReader("\nabc\n-12,9714\n\nSalvador\n"), &out)

	defF, err := p.Float("Lat", -10.5)
	if err != nil || math.Abs(defF-(-10.5)) > 1e-6 {
		t.Fatalf("default Float failed: %v, %v", defF, err)
	}

	commaF, err := p.Float("Lat", 0)
	if err != nil || math.Abs(commaF-(-12.9714)) > 1e-6 {
		t.Fatalf("comma Float failed: %v, %v", commaF, err)
	}

	defT, err := p.Text("Cidade", "Recife")
	if err != nil || defT != "Recife" {
		t.Fatalf("default Text failed: %q, %v", defT, err)
	}

	valT, err := p.Text("Cidade", "Recife")
	if err != nil || valT != "Salvador" {
		t.Fatalf("custom Text failed: %q, %v", valT, err)
	}
}

func TestPrompterChooseOneAndMultiSelect(t *testing.T) {
	var out bytes.Buffer
	p := NewPrompter(strings.NewReader("\n99\n2\n"), &out)
	opts := []string{"A", "B", "C"}

	idx1, err := p.ChooseOne("Escolha", opts, 0)
	if err != nil || idx1 != 0 {
		t.Fatalf("ChooseOne default failed: %d, %v", idx1, err)
	}

	idx2, err := p.ChooseOne("Escolha", opts, 0)
	if err != nil || idx2 != 1 {
		t.Fatalf("ChooseOne retry failed: %d, %v", idx2, err)
	}

	var out2 bytes.Buffer
	p2 := NewPrompter(strings.NewReader("t\nn\n1,3\n\n"), &out2)
	sel, err := p2.MultiSelect("Itens", opts, []bool{false, false, false})
	if err != nil {
		t.Fatalf("MultiSelect failed: %v", err)
	}
	if !sel[0] || sel[1] || !sel[2] {
		t.Fatalf("unexpected MultiSelect state: %v, want [true false true]", sel)
	}
}
