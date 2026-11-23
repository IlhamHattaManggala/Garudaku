package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestLSPServerInitialize(t *testing.T) {
	initReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]interface{}{},
	}
	body, _ := json.Marshal(initReq)
	input := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), string(body))

	in := bytes.NewBufferString(input)
	out := &bytes.Buffer{}

	server := NewServer(in, out)
	// Server.Serve() will process the message and return EOF when input buffer is empty
	_ = server.Serve()

	respOutput := out.String()
	if !strings.Contains(respOutput, "garudaku-lsp") {
		t.Fatalf("Respon LSP tidak memuat 'garudaku-lsp': %s", respOutput)
	}
	if !strings.Contains(respOutput, "textDocumentSync") {
		t.Fatalf("Respon LSP tidak memuat kapabilitas textDocumentSync")
	}
}

func TestLSPDiagnosticsAndCompletions(t *testing.T) {
	server := NewServer(nil, nil)

	uri := "file:///uji.gku"
	code := `
tetapkan x: Bilangan = 42
fungsi sapa(nama: Teks) {
	tampilkan(nama)
}
`
	server.docs[uri] = code
	outBuf := &bytes.Buffer{}
	server.out = outBuf

	server.validateAndPublish(uri, code)
	if !strings.Contains(outBuf.String(), "textDocument/publishDiagnostics") {
		t.Fatalf("LSP gagal menerbitkan diagnostik dokumen")
	}

	items := server.provideCompletions(uri, Position{Line: 3, Character: 0})
	foundKeyword := false
	foundFunction := false
	for _, item := range items {
		if item.Label == "fungsi" {
			foundKeyword = true
		}
		if item.Label == "sapa" {
			foundFunction = true
		}
	}

	if !foundKeyword {
		t.Fatalf("Autokomplesi kata kunci tidak ditemukan")
	}
	if !foundFunction {
		t.Fatalf("Autokomplesi fungsi lokal tidak ditemukan")
	}
}
