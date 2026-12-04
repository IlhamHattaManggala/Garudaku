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

func TestRemoteSQLDSNAndPlaceholders(t *testing.T) {
	drv, dsn, remote := parseRemoteSQLDSN("mysql://root:rahasia@localhost:3306/toko")
	if !remote || drv != "mysql" || dsn != "root:rahasia@tcp(localhost:3306)/toko?parseTime=true" {
		t.Fatalf("parse mysql:// gagal: drv=%s dsn=%s remote=%v", drv, dsn, remote)
	}

	drv2, dsn2, remote2 := parseRemoteSQLDSN("postgres://user:pass@db.contoh.id:5432/app?sslmode=disable")
	if !remote2 || drv2 != "postgres" || dsn2 != "postgres://user:pass@db.contoh.id:5432/app?sslmode=disable" {
		t.Fatalf("parse postgres:// gagal: drv=%s dsn=%s remote=%v", drv2, dsn2, remote2)
	}

	drv3, _, remote3 := parseRemoteSQLDSN("aplikasi.db")
	if remote3 || drv3 != "lokal" {
		t.Fatalf("jalur lokal harus terdeteksi lokal: drv=%s remote=%v", drv3, remote3)
	}

	pgQuery := convertQuestionToDollar("SELECT * FROM produk WHERE nama = '?' AND id = ? AND harga >= ?")
	expected := "SELECT * FROM produk WHERE nama = '?' AND id = $1 AND harga >= $2"
	if pgQuery != expected {
		t.Fatalf("konversi placeholder postgres salah:\ndidapat: %s\nharapan: %s", pgQuery, expected)
	}
}
