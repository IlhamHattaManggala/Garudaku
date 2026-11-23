package codegen

import (
	"os"
	"path/filepath"
	"testing"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

func TestWasmGeneration(t *testing.T) {
	src := `
tetapkan a = 10
tetapkan b = 25
tetapkan c = a + b
tampilkan(c)
`
	rep := diagnostics.NewReporter("uji_wasm.gku", src)
	lex := lexer.NewLexer("uji_wasm.gku", src, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()

	tmpDir := t.TempDir()
	wasmPath := filepath.Join(tmpDir, "uji_wasm.wasm")

	builder := NewWasmBuilder()
	err := builder.BuildWasm(prog, wasmPath)
	if err != nil {
		t.Fatalf("Gagal menghasilkan berkas WebAssembly: %v", err)
	}

	data, err := os.ReadFile(wasmPath)
	if err != nil {
		t.Fatalf("Gagal membaca berkas wasm: %v", err)
	}

	// Periksa header magic Wasm: \0asm (0x00, 0x61, 0x73, 0x6d)
	if len(data) < 8 {
		t.Fatalf("Ukuran wasm terlalu kecil: %d byte", len(data))
	}
	if data[0] != 0x00 || data[1] != 0x61 || data[2] != 0x73 || data[3] != 0x6D {
		t.Fatalf("Magic number WebAssembly salah: %x %x %x %x", data[0], data[1], data[2], data[3])
	}
	if data[4] != 0x01 || data[5] != 0x00 || data[6] != 0x00 || data[7] != 0x00 {
		t.Fatalf("Versi WebAssembly salah: %x %x %x %x", data[4], data[5], data[6], data[7])
	}

	// Periksa berkas pelari HTML pendamping
	htmlPath := filepath.Join(tmpDir, "uji_wasm.html")
	if _, err := os.Stat(htmlPath); err != nil {
		t.Fatalf("Berkas pelari HTML pendamping tidak dibuat: %v", err)
	}
}
