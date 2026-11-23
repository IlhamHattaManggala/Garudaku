package security

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSecurityAuditorWeakCrypto(t *testing.T) {
	src := `
gunakan kripto
tetapkan token = kripto.md5("rahasia")
`
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "uji_aman.gku")
	_ = os.WriteFile(filePath, []byte(src), 0644)

	auditor := NewSecurityAuditor()
	err := auditor.AuditPath(filePath)
	if err != nil {
		t.Fatalf("Audit gagal dijalankan: %v", err)
	}

	found := false
	for _, f := range auditor.Findings {
		if f.Code == "kripto-lemah" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Auditor gagal mendeteksi kripto-lemah (MD5)")
	}
}

func TestSecurityAuditorSecretLeak(t *testing.T) {
	src := `
tetapkan api_key = "ghp_1234567890abcdef1234567890abcdef1234"
tampilkan("Uji")
`
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "uji_rahasia.gku")
	_ = os.WriteFile(filePath, []byte(src), 0644)

	auditor := NewSecurityAuditor()
	err := auditor.AuditPath(filePath)
	if err != nil {
		t.Fatalf("Audit gagal dijalankan: %v", err)
	}

	found := false
	for _, f := range auditor.Findings {
		if f.Code == "rahasia-bocor" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Auditor gagal mendeteksi rahasia-bocor")
	}
}
