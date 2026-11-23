package codegen

import (
	"os"
	"path/filepath"
	"testing"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

func TestARM64ELFGeneration(t *testing.T) {
	src := `
tetapkan x = 42
tampilkan(x)
`
	rep := diagnostics.NewReporter("arm64_uji.gku", src)
	lex := lexer.NewLexer("arm64_uji.gku", src, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()

	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "program_arm64")

	builder := NewNativeBuilder(PlatformLinuxARM64)
	err := builder.Build(prog, outPath)
	if err != nil {
		t.Fatalf("Gagal menghasilkan biner ARM64: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("Gagal membaca berkas ARM64: %v", err)
	}

	// Periksa header ELF: 0x7F 'E' 'L' 'F'
	if len(data) < 64 {
		t.Fatalf("Ukuran biner ELF terlalu kecil")
	}
	if data[0] != 0x7F || data[1] != 'E' || data[2] != 'L' || data[3] != 'F' {
		t.Fatalf("Magic header ELF salah")
	}

	// Periksa e_machine: EM_AARCH64 (0xB7, 183)
	machine := uint16(data[18]) | (uint16(data[19]) << 8)
	if machine != 0xB7 {
		t.Fatalf("e_machine seharusnya EM_AARCH64 (0xB7), didapat: 0x%X", machine)
	}
}

