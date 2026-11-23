package formatter

import (
	"strings"
	"testing"
)

func TestFormatterCanonicalOutput(t *testing.T) {
	input := `
tetapkan x=10+20*30
fungsi hitung(a:Bilangan,b:Bilangan):Bilangan{
jika a>b{
kembalikan a-b
}selain{
kembalikan b-a
}
}
`

	f := NewFormatter()
	formatted, err := f.FormatSource(input)
	if err != nil {
		t.Fatalf("formatter error: %v", err)
	}

	expectedParts := []string{
		"tetapkan x = 10 + 20 * 30",
		"fungsi hitung(a: Bilangan, b: Bilangan): Bilangan {",
		"    jika a > b {",
		"        kembalikan a - b",
		"    } selain {",
		"        kembalikan b - a",
		"    }",
		"}",
	}

	for _, part := range expectedParts {
		if !strings.Contains(formatted, part) {
			t.Errorf("hasil format tidak memuat: %q\nHasil lengkap:\n%s", part, formatted)
		}
	}
}

