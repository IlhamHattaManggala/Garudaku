package stdlib

import (
	"testing"
)

func TestSQLModule(t *testing.T) {
	mod := GetModule("sql")
	if mod == nil {
		t.Fatal("modul sql tidak ditemukan")
	}

	bukaFn := mod.Members["buka"].(BuiltinFunction)
	eksekusiFn := mod.Members["eksekusi"].(BuiltinFunction)
	kueriFn := mod.Members["kueri"].(BuiltinFunction)
	tutupFn := mod.Members["tutup"].(BuiltinFunction)

	// Buka database in-memory
	dbID, err := bukaFn([]interface{}{":memori:"})
	if err != nil {
		t.Fatalf("gagal buka db: %v", err)
	}

	// CREATE TABLE
	_, err = eksekusiFn([]interface{}{dbID, "CREATE TABLE pengguna (id, nama, skor)"})
	if err != nil {
		t.Fatalf("gagal create table: %v", err)
	}

	// INSERT
	_, err = eksekusiFn([]interface{}{dbID, "INSERT INTO pengguna (id, nama, skor) VALUES (1, 'Budi', 95)"})
	if err != nil {
		t.Fatalf("gagal insert 1: %v", err)
	}
	_, err = eksekusiFn([]interface{}{dbID, "INSERT INTO pengguna (id, nama, skor) VALUES (2, 'Siti', 98)"})
	if err != nil {
		t.Fatalf("gagal insert 2: %v", err)
	}

	// SELECT
	rowsRaw, err := kueriFn([]interface{}{dbID, "SELECT * FROM pengguna WHERE id = 2"})
	if err != nil {
		t.Fatalf("gagal select: %v", err)
	}
	rows := rowsRaw.([]interface{})
	if len(rows) != 1 {
		t.Fatalf("seharusnya 1 baris, didapat: %d", len(rows))
	}
	firstRow := rows[0].(map[string]interface{})
	if firstRow["nama"] != "Siti" {
		t.Fatalf("nama salah, didapat: %v", firstRow["nama"])
	}

	// Tutup
	_, _ = tutupFn([]interface{}{dbID})
}
