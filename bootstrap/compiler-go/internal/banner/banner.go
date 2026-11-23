package banner

import (
	"fmt"
	"strings"
)

const (
	EmasTerang = "\033[38;2;251;191;36m"
	EmasPekat  = "\033[38;2;217;119;6m"
	Merah      = "\033[38;2;220;38;38m"
	Putih      = "\033[38;2;255;255;255m"
	Abu        = "\033[38;2;148;163;184m"
	Hijau      = "\033[38;2;16;185;129m"
	Biru       = "\033[38;2;56;189;248m"
	Tebal      = "\033[1m"
	Reset      = "\033[0m"
)

// BenderaMerahPutihLines mengembalikan baris-baris bendera Indonesia Merah Putih persegi panjang tanpa gradasi dan tanpa tiang.
// Rasio mengikuti standar resmi 2:3 dengan tinggi 12 baris karakter (6 merah, 6 putih) dan lebar 36 karakter.
func BenderaMerahPutihLines() []string {
	merah := Merah
	putih := Putih
	rst := Reset
	lebar := 36

	lines := make([]string, 12)
	barisMerah := "  " + merah + strings.Repeat("█", lebar) + rst
	barisPutih := "  " + putih + strings.Repeat("█", lebar) + rst

	for i := 0; i < 6; i++ {
		lines[i] = barisMerah
	}
	for i := 6; i < 12; i++ {
		lines[i] = barisPutih
	}
	return lines
}

// GarudaArtLines adalah alias untuk BenderaMerahPutihLines demi menjaga kompatibilitas pemanggil internal.
func GarudaArtLines() []string {
	return BenderaMerahPutihLines()
}

// PrintBanner mencetak bendera Merah Putih persegi panjang dan judul resmi Garudaku di terminal.
func PrintBanner(version string) {
	for _, line := range BenderaMerahPutihLines() {
		fmt.Println(line)
	}
	fmt.Println()
	fmt.Println("  " + Tebal + EmasTerang + "G A R U D A K U" + Reset + " — " + Putih + "Bahasa Pemrograman Mandiri Indonesia" + Reset)
	vStr := version
	if !strings.HasPrefix(vStr, "Garudaku version") {
		vStr = "Garudaku version " + version
	}
	fmt.Println("  " + Abu + vStr + " • Framework Nusantara v1.0.0" + Reset)
	fmt.Println()
}

// PrintServerBanner mencetak bendera Merah Putih persegi panjang dan informasi peladen aktif berdampingan (side-by-side).
func PrintServerBanner(port int, entryFile, envName, dbPath string) {
	art := BenderaMerahPutihLines()
	if envName == "" {
		envName = "pengembangan"
	}
	if dbPath == "" {
		dbPath = "aplikasi.db (SQLite)"
	}
	if entryFile == "" {
		entryFile = "sumber/utama.gku"
	}

	meta := []string{
		Tebal + EmasTerang + "GARUDAKU" + Reset + " — " + Putih + "Framework Nusantara" + Reset,
		Abu + "Peladen web lokal berhasil dijalankan" + Reset,
		"",
		Tebal + "Status" + Reset + "      : " + Hijau + "Melayani Permintaan (HTTP 200)" + Reset,
		Tebal + "Alamat Web" + Reset + "  : " + Biru + fmt.Sprintf("http://localhost:%d", port) + Reset,
		Tebal + "Titik Masuk" + Reset + " : " + Putih + entryFile + Reset,
		Tebal + "Lingkungan" + Reset + "  : " + Abu + envName + Reset,
		Tebal + "Basis Data" + Reset + "  : " + Abu + dbPath + Reset,
		"",
		Abu + "Tekan " + Tebal + "CTRL+C" + Reset + Abu + " untuk menghentikan peladen." + Reset,
		Abu + strings.Repeat("-", 38) + Reset,
		Abu + "Dokumentasi : https://garudaku.dev/dok" + Reset,
	}

	for i := 0; i < len(art); i++ {
		m := ""
		if i < len(meta) {
			m = meta[i]
		}
		if m != "" {
			fmt.Println(art[i] + "   " + m)
		} else {
			fmt.Println(art[i])
		}
	}
	fmt.Println()
}
