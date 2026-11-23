package stdlib

import (
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

// UIComponent merepresentasikan satu elemen grafis dalam jendela.
type UIComponent struct {
	Type     string      `json:"tipe"` // "label", "tombol", "masukan"
	Text     string      `json:"teks"`
	Callback interface{} `json:"-"`
}

func initAntarmuka() {
	m := &Module{
		Name:    "antarmuka",
		Members: make(map[string]interface{}),
	}

	// antarmuka.pesan(judul, isi) -> Bilangan
	m.Members["pesan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return int64(0), fmt.Errorf("antarmuka.pesan membutuhkan minimal 2 argumen: judul dan isi")
		}
		judul := fmt.Sprint(args[0])
		isi := fmt.Sprint(args[1])

		if ffiMod := GetModule("ffi"); ffiMod != nil {
			if boxFn, ok := ffiMod.Members["kotak_pesan"].(BuiltinFunction); ok {
				return boxFn([]interface{}{judul, isi})
			}
		}

		fmt.Printf("\n+============================================================+\n")
		fmt.Printf("| [PESAN GUI] %-46s |\n", judul)
		fmt.Printf("+------------------------------------------------------------+\n")
		fmt.Printf("| %-58s |\n", isi)
		fmt.Printf("+============================================================+\n\n")
		return int64(1), nil
	})

	// antarmuka.konfirmasi(judul, pertanyaan) -> Logika (benar jika Ya)
	m.Members["konfirmasi"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("antarmuka.konfirmasi membutuhkan 2 argumen: judul dan pertanyaan")
		}
		judul := fmt.Sprint(args[0])
		pertanyaan := fmt.Sprint(args[1])

		if runtime.GOOS == "windows" {
			if ffiMod := GetModule("ffi"); ffiMod != nil {
				if callFn, ok := ffiMod.Members["panggil"].(BuiltinFunction); ok {
					if loadFn, ok2 := ffiMod.Members["muat"].(BuiltinFunction); ok2 {
						if h, err := loadFn([]interface{}{"user32.dll"}); err == nil {
							// MB_YESNO = 0x00000004, MB_ICONQUESTION = 0x00000020 -> 0x24
							// IDYES = 6
							ret, _ := callFn([]interface{}{h, "MessageBoxW", []interface{}{int64(0), pertanyaan, judul, int64(0x24)}})
							return toInt(ret) == 6, nil
						}
					}
				}
			}
		}

		fmt.Printf("\n[KONFIRMASI] %s\n%s (Y/n): ", judul, pertanyaan)
		var input string
		fmt.Scanln(&input)
		trimmed := strings.ToLower(strings.TrimSpace(input))
		return trimmed == "" || trimmed == "y" || trimmed == "ya", nil
	})

	// antarmuka.buat_jendela(judul, lebar, tinggi) -> Peta Objek Jendela
	m.Members["buat_jendela"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		judul := "Aplikasi Garudaku"
		lebar := int64(640)
		tinggi := int64(480)

		if len(args) >= 1 {
			judul = fmt.Sprint(args[0])
		}
		if len(args) >= 2 {
			lebar = toInt(args[1])
		}
		if len(args) >= 3 {
			tinggi = toInt(args[2])
		}

		var components []*UIComponent
		var compMu sync.Mutex

		window := make(map[string]interface{})
		window["judul"] = judul
		window["lebar"] = lebar
		window["tinggi"] = tinggi

		// jendela.tambah_label(teks)
		window["tambah_label"] = BuiltinFunction(func(cArgs []interface{}) (interface{}, error) {
			if len(cArgs) < 1 {
				return false, fmt.Errorf("tambah_label membutuhkan teks")
			}
			compMu.Lock()
			components = append(components, &UIComponent{
				Type: "label",
				Text: fmt.Sprint(cArgs[0]),
			})
			compMu.Unlock()
			return true, nil
		})

		// jendela.tambah_tombol(label, callback)
		window["tambah_tombol"] = BuiltinFunction(func(cArgs []interface{}) (interface{}, error) {
			if len(cArgs) < 1 {
				return false, fmt.Errorf("tambah_tombol membutuhkan teks label")
			}
			label := fmt.Sprint(cArgs[0])
			var cb interface{}
			if len(cArgs) >= 2 {
				cb = cArgs[1]
			}
			compMu.Lock()
			components = append(components, &UIComponent{
				Type:     "tombol",
				Text:     label,
				Callback: cb,
			})
			compMu.Unlock()
			return true, nil
		})

		// jendela.tambah_masukan(placeholder)
		window["tambah_masukan"] = BuiltinFunction(func(cArgs []interface{}) (interface{}, error) {
			ph := "Masukkan teks..."
			if len(cArgs) >= 1 {
				ph = fmt.Sprint(cArgs[0])
			}
			compMu.Lock()
			components = append(components, &UIComponent{
				Type: "masukan",
				Text: ph,
			})
			compMu.Unlock()
			return true, nil
		})

		// jendela.tampilkan()
		window["tampilkan"] = BuiltinFunction(func(cArgs []interface{}) (interface{}, error) {
			port := 19450 + int(time.Now().Unix()%1000)

			// Buat server UI HTML lokal loopback
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				var html strings.Builder
				html.WriteString(fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="utf-8">
<title>%s</title>
<style>
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0f172a; color: #f8fafc; margin: 0; padding: 24px; }
  h1 { font-size: 1.25rem; color: #38bdf8; margin-bottom: 20px; border-bottom: 1px solid #334155; padding-bottom: 10px; }
  .komponen-list { display: flex; flex-direction: column; gap: 14px; max-width: 480px; }
  .label { font-size: 0.95rem; color: #e2e8f0; }
  .masukan { background: #1e293b; border: 1px solid #475569; color: #fff; padding: 10px 14px; border-radius: 6px; font-size: 0.9rem; outline: none; }
  .tombol { background: #0284c7; color: #fff; border: none; padding: 10px 18px; border-radius: 6px; font-weight: 600; cursor: pointer; transition: background 0.2s; }
  .tombol:hover { background: #0369a1; }
  #log { margin-top: 24px; padding: 12px; background: #020617; border: 1px solid #1e293b; border-radius: 6px; font-family: monospace; font-size: 0.85rem; color: #34d399; min-height: 80px; }
</style>
</head>
<body>
<h1>[GARUDAKU GUI] %s</h1>
<div class="komponen-list">
`, judul, judul))

				compMu.Lock()
				for i, comp := range components {
					switch comp.Type {
					case "label":
						html.WriteString(fmt.Sprintf(`<div class="label">%s</div>`, comp.Text))
					case "masukan":
						html.WriteString(fmt.Sprintf(`<input class="masukan" type="text" placeholder="%s">`, comp.Text))
					case "tombol":
						html.WriteString(fmt.Sprintf(`<button class="tombol" onclick="klik(%d)">%s</button>`, i, comp.Text))
					}
				}
				compMu.Unlock()

				html.WriteString(`</div>
<div id="log">Status: Jendela siap dan terhubung.</div>
<script>
function klik(idx) {
  fetch('/klik?id=' + idx)
    .then(r => r.text())
    .then(msg => { document.getElementById('log').textContent = '[Aksi]: ' + msg; });
}
</script>
</body>
</html>`)
				w.Write([]byte(html.String()))
			})

			mux.HandleFunc("/klik", func(w http.ResponseWriter, r *http.Request) {
				idxStr := r.URL.Query().Get("id")
				var idx int
				fmt.Sscanf(idxStr, "%d", &idx)
				compMu.Lock()
				if idx >= 0 && idx < len(components) {
					comp := components[idx]
					compMu.Unlock()
					if fn, isFn := comp.Callback.(func(...interface{}) interface{}); isFn {
						res := fn()
						w.Write([]byte(fmt.Sprint(res)))
						return
					}
					w.Write([]byte("Tombol " + comp.Text + " diklik."))
					return
				}
				compMu.Unlock()
				w.Write([]byte("OK"))
			})

			server := &http.Server{
				Addr:    fmt.Sprintf("127.0.0.1:%d", port),
				Handler: mux,
			}

			go func() {
				_ = server.ListenAndServe()
			}()

			url := fmt.Sprintf("http://127.0.0.1:%d", port)
			if runtime.GOOS == "windows" {
				// Coba buka dengan Edge app mode (jendela murni tanpa browser toolbar)
				appCmd := exec.Command("cmd", "/c", "start", "msedge", fmt.Sprintf("--app=%s", url), fmt.Sprintf("--window-size=%d,%d", lebar, tinggi))
				if err := appCmd.Start(); err != nil {
					// Fallback ke default browser
					_ = exec.Command("cmd", "/c", "start", url).Start()
				}
			} else {
				_ = exec.Command("xdg-open", url).Start()
			}

			fmt.Printf("Jendela antarmuka grafis '%s' berjalan di %s\n", judul, url)
			return true, nil
		})

		return window, nil
	})

	registerModule(m)
}
