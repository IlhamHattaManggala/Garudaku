package stdlib

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMatematikaModule(t *testing.T) {
	mod := GetModule("matematika")
	if mod == nil {
		t.Fatal("modul matematika tidak ditemukan")
	}

	// akar(16) == 4.0
	akarFn := mod.Members["akar"].(BuiltinFunction)
	res, err := akarFn([]interface{}{16.0})
	if err != nil || res.(float64) != 4.0 {
		t.Fatalf("akar(16) salah: %v, err: %v", res, err)
	}

	// pangkat(2, 3) == 8.0
	pangkatFn := mod.Members["pangkat"].(BuiltinFunction)
	res, err = pangkatFn([]interface{}{2.0, 3.0})
	if err != nil || res.(float64) != 8.0 {
		t.Fatalf("pangkat(2, 3) salah: %v, err: %v", res, err)
	}

	// mutlak(-42) == 42
	mutlakFn := mod.Members["mutlak"].(BuiltinFunction)
	res, err = mutlakFn([]interface{}{int64(-42)})
	if err != nil || res.(int64) != 42 {
		t.Fatalf("mutlak(-42) salah: %v, err: %v", res, err)
	}
}

func TestTeksModule(t *testing.T) {
	mod := GetModule("teks")
	if mod == nil {
		t.Fatal("modul teks tidak ditemukan")
	}

	// panjang("Garudaku") == 8
	panjangFn := mod.Members["panjang"].(BuiltinFunction)
	res, err := panjangFn([]interface{}{"Garudaku"})
	if err != nil || res.(int64) != 8 {
		t.Fatalf("panjang teks salah: %v, err: %v", res, err)
	}

	// huruf_besar("halo") == "HALO"
	upperFn := mod.Members["huruf_besar"].(BuiltinFunction)
	res, err = upperFn([]interface{}{"halo"})
	if err != nil || res.(string) != "HALO" {
		t.Fatalf("huruf_besar salah: %v, err: %v", res, err)
	}

	// potong("Indonesia", 0, 4) == "Indo"
	potongFn := mod.Members["potong"].(BuiltinFunction)
	res, err = potongFn([]interface{}{"Indonesia", int64(0), int64(4)})
	if err != nil || res.(string) != "Indo" {
		t.Fatalf("potong teks salah: %v, err: %v", res, err)
	}
}

func TestBerkasModule(t *testing.T) {
	mod := GetModule("berkas")
	if mod == nil {
		t.Fatal("modul berkas tidak ditemukan")
	}

	tmpFile := filepath.Join(os.TempDir(), "test_garudaku.txt")
	defer os.Remove(tmpFile)

	// tulis
	tulisFn := mod.Members["tulis"].(BuiltinFunction)
	_, err := tulisFn([]interface{}{tmpFile, "Halo Garudaku!"})
	if err != nil {
		t.Fatalf("gagal menulis berkas: %v", err)
	}

	// baca
	bacaFn := mod.Members["baca"].(BuiltinFunction)
	content, err := bacaFn([]interface{}{tmpFile})
	if err != nil || content.(string) != "Halo Garudaku!" {
		t.Fatalf("konten berkas tidak sesuai: %v, err: %v", content, err)
	}

	// apakah_ada
	adaFn := mod.Members["apakah_ada"].(BuiltinFunction)
	ada, _ := adaFn([]interface{}{tmpFile})
	if !ada.(bool) {
		t.Fatalf("berkas seharusnya ada")
	}
}

func TestJSONModule(t *testing.T) {
	mod := GetModule("json")
	if mod == nil {
		t.Fatal("modul json tidak ditemukan")
	}

	validFn := mod.Members["valid"].(BuiltinFunction)
	res, err := validFn([]interface{}{`{"nama": "Garudaku", "versi": 1}`})
	if err != nil || !res.(bool) {
		t.Fatalf("json.valid seharusnya benar: %v, err: %v", res, err)
	}

	uraiFn := mod.Members["urai"].(BuiltinFunction)
	data, err := uraiFn([]interface{}{`{"nama": "Garudaku"}`})
	if err != nil {
		t.Fatalf("json.urai gagal: %v", err)
	}
	peta, ok := data.(map[string]interface{})
	if !ok || peta["nama"] != "Garudaku" {
		t.Fatalf("hasil urai tidak sesuai: %v", data)
	}

	susunFn := mod.Members["susun"].(BuiltinFunction)
	str, err := susunFn([]interface{}{map[string]interface{}{"skor": int64(100)}})
	if err != nil {
		t.Fatalf("json.susun gagal: %v", err)
	}
	if str.(string) != `{"skor":100}` {
		t.Fatalf("json.susun tidak sesuai: %s", str)
	}
}

func TestJaringanModule(t *testing.T) {
	mod := GetModule("jaringan")
	if mod == nil {
		t.Fatal("modul jaringan tidak ditemukan")
	}

	// Gunakan httptest server lokal untuk pengujian jaringan tanpa koneksi internet eksternal
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte("diterima"))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Halo dari server lokal"))
	}))
	defer ts.Close()

	ambilFn := mod.Members["ambil"].(BuiltinFunction)
	body, err := ambilFn([]interface{}{ts.URL})
	if err != nil || body.(string) != "Halo dari server lokal" {
		t.Fatalf("jaringan.ambil gagal: %v, err: %v", body, err)
	}

	statusFn := mod.Members["status_kode"].(BuiltinFunction)
	code, err := statusFn([]interface{}{ts.URL})
	if err != nil || code.(int64) != 200 {
		t.Fatalf("jaringan.status_kode gagal: %v, err: %v", code, err)
	}

	kirimFn := mod.Members["kirim"].(BuiltinFunction)
	res, err := kirimFn([]interface{}{ts.URL, "POST", "data uji", "text/plain"})
	if err != nil || res.(string) != "diterima" {
		t.Fatalf("jaringan.kirim gagal: %v, err: %v", res, err)
	}
}

func TestDaftarModule(t *testing.T) {
	mod := GetModule("daftar")
	if mod == nil {
		t.Fatal("modul daftar tidak ditemukan")
	}

	// panjang
	panjangFn := mod.Members["panjang"].(BuiltinFunction)
	lenRes, err := panjangFn([]interface{}{[]interface{}{10, 20, 30}})
	if err != nil || lenRes.(int64) != 3 {
		t.Fatalf("daftar.panjang gagal: %v, err: %v", lenRes, err)
	}

	// tambah
	tambahFn := mod.Members["tambah"].(BuiltinFunction)
	tambahRes, err := tambahFn([]interface{}{[]interface{}{"A", "B"}, "C"})
	if err != nil || len(tambahRes.([]interface{})) != 3 {
		t.Fatalf("daftar.tambah gagal: %v, err: %v", tambahRes, err)
	}

	// apakah_mengandung
	adaFn := mod.Members["apakah_mengandung"].(BuiltinFunction)
	adaRes, err := adaFn([]interface{}{[]interface{}{"apel", "jeruk"}, "apel"})
	if err != nil || !adaRes.(bool) {
		t.Fatalf("daftar.apakah_mengandung gagal: %v, err: %v", adaRes, err)
	}

	// gabung
	gabungFn := mod.Members["gabung"].(BuiltinFunction)
	gabungRes, err := gabungFn([]interface{}{[]interface{}{"Satu", "Dua", "Tiga"}, " - "})
	if err != nil || gabungRes.(string) != "Satu - Dua - Tiga" {
		t.Fatalf("daftar.gabung gagal: %v, err: %v", gabungRes, err)
	}

	// balik
	balikFn := mod.Members["balik"].(BuiltinFunction)
	balikRes, err := balikFn([]interface{}{[]interface{}{1, 2, 3}})
	if err != nil {
		t.Fatalf("daftar.balik gagal: %v", err)
	}
	bList := balikRes.([]interface{})
	if bList[0] != 3 || bList[2] != 1 {
		t.Fatalf("daftar.balik salah urutan: %v", bList)
	}

	// urutkan
	urutFn := mod.Members["urutkan"].(BuiltinFunction)
	urutRes, err := urutFn([]interface{}{[]interface{}{50, 10, 30}})
	if err != nil {
		t.Fatalf("daftar.urutkan gagal: %v", err)
	}
	uList := urutRes.([]interface{})
	if toInt(uList[0]) != 10 || toInt(uList[2]) != 50 {
		t.Fatalf("daftar.urutkan salah urutan: %v", uList)
	}
}

func TestPetaModule(t *testing.T) {
	mod := GetModule("peta")
	if mod == nil {
		t.Fatal("modul peta tidak ditemukan")
	}

	p := map[string]interface{}{"nama": "Garudaku", "versi": int64(1)}

	// ukuran
	ukuranFn := mod.Members["ukuran"].(BuiltinFunction)
	uRes, err := ukuranFn([]interface{}{p})
	if err != nil || uRes.(int64) != 2 {
		t.Fatalf("peta.ukuran gagal: %v, err: %v", uRes, err)
	}

	// apakah_ada
	adaFn := mod.Members["apakah_ada"].(BuiltinFunction)
	adaRes, err := adaFn([]interface{}{p, "nama"})
	if err != nil || !adaRes.(bool) {
		t.Fatalf("peta.apakah_ada gagal: %v, err: %v", adaRes, err)
	}

	// ambil
	ambilFn := mod.Members["ambil"].(BuiltinFunction)
	ambilRes, err := ambilFn([]interface{}{p, "nama"})
	if err != nil || ambilRes.(string) != "Garudaku" {
		t.Fatalf("peta.ambil gagal: %v, err: %v", ambilRes, err)
	}
}

func TestSistemArgumen(t *testing.T) {
	SetCLIArgs([]string{"jalankan", "server", "8080"})
	defer SetCLIArgs([]string{})

	mod := GetModule("sistem")
	if mod == nil {
		t.Fatal("modul sistem tidak ditemukan")
	}

	argFn := mod.Members["argumen"].(BuiltinFunction)
	args, err := argFn([]interface{}{})
	if err != nil {
		t.Fatalf("sistem.argumen gagal: %v", err)
	}
	list := args.([]interface{})
	if len(list) != 3 || list[0] != "jalankan" || list[2] != "8080" {
		t.Fatalf("hasil sistem.argumen tidak sesuai: %v", list)
	}
}

func TestKriptoModule(t *testing.T) {
	mod := GetModule("kripto")
	if mod == nil {
		t.Fatal("modul kripto tidak ditemukan")
	}

	// sha256
	shaFn := mod.Members["sha256"].(BuiltinFunction)
	res, err := shaFn([]interface{}{"halo"})
	if err != nil || len(res.(string)) != 64 {
		t.Fatalf("kripto.sha256 gagal: %v, err: %v", res, err)
	}

	// base64_enkode & dekode
	enkodeFn := mod.Members["base64_enkode"].(BuiltinFunction)
	dekodeFn := mod.Members["base64_dekode"].(BuiltinFunction)
	b64, err := enkodeFn([]interface{}{"Garudaku 2026"})
	if err != nil {
		t.Fatalf("kripto.base64_enkode gagal: %v", err)
	}
	asli, err := dekodeFn([]interface{}{b64})
	if err != nil || asli.(string) != "Garudaku 2026" {
		t.Fatalf("kripto.base64_dekode gagal: %v, err: %v", asli, err)
	}

	// uuid
	uuidFn := mod.Members["uuid"].(BuiltinFunction)
	u, err := uuidFn([]interface{}{})
	if err != nil || len(u.(string)) != 36 {
		t.Fatalf("kripto.uuid gagal: %v, err: %v", u, err)
	}
}



