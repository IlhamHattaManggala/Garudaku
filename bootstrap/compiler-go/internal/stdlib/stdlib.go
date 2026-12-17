package stdlib

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CLIArgs menyimpan argumen baris perintah yang diteruskan ke skrip
var CLIArgs []string

// SetCLIArgs mengatur argumen baris perintah untuk modul sistem
func SetCLIArgs(args []string) {
	CLIArgs = args
}

// GetCLIArgs mengembalikan argumen baris perintah saat ini
func GetCLIArgs() []string {
	return CLIArgs
}

// BuiltinFunction adalah fungsi standar yang dapat dipanggil runtime Garudaku.
type BuiltinFunction func(args []interface{}) (interface{}, error)

// Module merepresentasikan modul pustaka standar Garudaku.
type Module struct {
	Name    string
	Members map[string]interface{}
}

var modules = map[string]*Module{}

func init() {
	initMatematika()
	initTeks()
	initBerkas()
	initWaktu()
	initSistem()
	initJSON()
	initJaringan()
	initDaftar()
	initPeta()
	initKripto()
	initTemplat()
	initBasisData()
	initTerminal()
	initArsip()
	initFFI()
	initSQL()
	initAntarmuka()
}

// GetModule mengembalikan modul pustaka standar berdasarkan namanya.
func GetModule(name string) *Module {
	return modules[name]
}

// IsBuiltin memeriksa apakah nama adalah pustaka standar resmi.
func IsBuiltin(name string) bool {
	_, ok := modules[name]
	return ok
}

// ListModules mengembalikan daftar semua nama modul standar yang tersedia.
func ListModules() []string {
	var list []string
	for k := range modules {
		list = append(list, k)
	}
	return list
}

func registerModule(m *Module) {
	modules[m.Name] = m
}

func initMatematika() {
	m := &Module{
		Name:    "matematika",
		Members: make(map[string]interface{}),
	}

	m.Members["PI"] = math.Pi
	m.Members["E"] = math.E

	m.Members["akar"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return 0.0, fmt.Errorf("matematika.akar mengharapkan 1 argumen")
		}
		f := toFloat(args[0])
		return math.Sqrt(f), nil
	})

	m.Members["pangkat"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return 0.0, fmt.Errorf("matematika.pangkat mengharapkan 2 argumen")
		}
		x := toFloat(args[0])
		y := toFloat(args[1])
		return math.Pow(x, y), nil
	})

	m.Members["mutlak"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return 0.0, fmt.Errorf("matematika.mutlak mengharapkan 1 argumen")
		}
		if i, ok := args[0].(int64); ok {
			if i < 0 {
				return -i, nil
			}
			return i, nil
		}
		return math.Abs(toFloat(args[0])), nil
	})

	m.Members["bulat"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("matematika.bulat mengharapkan 1 argumen")
		}
		return int64(math.Round(toFloat(args[0]))), nil
	})

	maksFn := BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return 0.0, fmt.Errorf("matematika.maks mengharapkan 2 argumen")
		}
		a := toFloat(args[0])
		b := toFloat(args[1])
		return math.Max(a, b), nil
	})
	m.Members["maks"] = maksFn
	m.Members["maksimal"] = maksFn

	minFn := BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return 0.0, fmt.Errorf("matematika.min mengharapkan 2 argumen")
		}
		a := toFloat(args[0])
		b := toFloat(args[1])
		return math.Min(a, b), nil
	})
	m.Members["min"] = minFn
	m.Members["minimal"] = minFn

	m.Members["ke_bilangan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("matematika.ke_bilangan membutuhkan 1 argumen")
		}
		return toInt(args[0]), nil
	})

	registerModule(m)
}

func initTeks() {
	m := &Module{
		Name:    "teks",
		Members: make(map[string]interface{}),
	}

	m.Members["ke_bilangan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("teks.ke_bilangan membutuhkan 1 argumen")
		}
		return toInt(args[0]), nil
	})

	m.Members["panjang"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("teks.panjang mengharapkan 1 argumen")
		}
		return int64(len([]rune(fmt.Sprint(args[0])))), nil
	})

	m.Members["huruf_besar"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("teks.huruf_besar mengharapkan 1 argumen")
		}
		return strings.ToUpper(fmt.Sprint(args[0])), nil
	})

	m.Members["huruf_kecil"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("teks.huruf_kecil mengharapkan 1 argumen")
		}
		return strings.ToLower(fmt.Sprint(args[0])), nil
	})

	m.Members["potong"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 3 {
			return "", fmt.Errorf("teks.potong mengharapkan 3 argumen (teks, awal, akhir)")
		}
		runes := []rune(fmt.Sprint(args[0]))
		start := toInt(args[1])
		end := toInt(args[2])
		if start < 0 {
			start = 0
		}
		if end > int64(len(runes)) {
			end = int64(len(runes))
		}
		if start > end {
			return "", nil
		}
		return string(runes[start:end]), nil
	})

	m.Members["ganti"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 3 {
			return "", fmt.Errorf("teks.ganti mengharapkan 3 argumen (teks, lama, baru)")
		}
		return strings.ReplaceAll(fmt.Sprint(args[0]), fmt.Sprint(args[1]), fmt.Sprint(args[2])), nil
	})

	m.Members["apakah_mengandung"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("teks.apakah_mengandung mengharapkan 2 argumen")
		}
		return strings.Contains(fmt.Sprint(args[0]), fmt.Sprint(args[1])), nil
	})

	m.Members["format"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", nil
		}
		templat := fmt.Sprint(args[0])
		for i := 1; i < len(args); i++ {
			placeholder := fmt.Sprintf("{%d}", i-1)
			templat = strings.ReplaceAll(templat, placeholder, fmt.Sprint(args[i]))
		}
		return templat, nil
	})

	m.Members["pisahkan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("teks.pisahkan mengharapkan 2 argumen (teks, pemisah)")
		}
		str := fmt.Sprint(args[0])
		sep := fmt.Sprint(args[1])
		parts := strings.Split(str, sep)
		res := make([]interface{}, len(parts))
		for i, p := range parts {
			res[i] = p
		}
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	m.Members["pangkas"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("teks.pangkas mengharapkan 1 argumen (teks)")
		}
		return strings.TrimSpace(fmt.Sprint(args[0])), nil
	})

	m.Members["awalan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("teks.awalan mengharapkan 2 argumen (teks, awalan)")
		}
		return strings.HasPrefix(fmt.Sprint(args[0]), fmt.Sprint(args[1])), nil
	})

	m.Members["akhiran"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("teks.akhiran mengharapkan 2 argumen (teks, akhiran)")
		}
		return strings.HasSuffix(fmt.Sprint(args[0]), fmt.Sprint(args[1])), nil
	})

	m.Members["indeks"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return int64(-1), fmt.Errorf("teks.indeks mengharapkan 2 argumen (teks, subteks)")
		}
		return int64(strings.Index(fmt.Sprint(args[0]), fmt.Sprint(args[1]))), nil
	})

	m.Members["kode"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("teks.kode mengharapkan 1 argumen karakter")
		}
		str := fmt.Sprint(args[0])
		runes := []rune(str)
		if len(runes) == 0 {
			return int64(0), nil
		}
		return int64(runes[0]), nil
	})

	m.Members["dari_kode"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("teks.dari_kode mengharapkan 1 argumen kode numerik")
		}
		return string(rune(toInt(args[0]))), nil
	})

	registerModule(m)
}

func initBerkas() {
	m := &Module{
		Name:    "berkas",
		Members: make(map[string]interface{}),
	}

	m.Members["baca"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("berkas.baca mengharapkan 1 argumen jalur berkas")
		}
		data, err := os.ReadFile(fmt.Sprint(args[0]))
		if err != nil {
			return "", err
		}
		return string(data), nil
	})

	m.Members["tulis"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("berkas.tulis mengharapkan 2 argumen (jalur, konten)")
		}
		path := fmt.Sprint(args[0])
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			_ = os.MkdirAll(dir, 0755)
		}
		err := os.WriteFile(path, []byte(fmt.Sprint(args[1])), 0644)
		return err == nil, err
	})

	m.Members["apakah_ada"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, fmt.Errorf("berkas.apakah_ada mengharapkan 1 argumen")
		}
		_, err := os.Stat(fmt.Sprint(args[0]))
		return err == nil, nil
	})

	m.Members["hapus"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, fmt.Errorf("berkas.hapus mengharapkan 1 argumen")
		}
		err := os.Remove(fmt.Sprint(args[0]))
		return err == nil, err
	})

	m.Members["buat_direktori"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, fmt.Errorf("berkas.buat_direktori mengharapkan 1 argumen jalur")
		}
		err := os.MkdirAll(fmt.Sprint(args[0]), 0755)
		return err == nil, err
	})

	m.Members["tulis_base64"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("berkas.tulis_base64 mengharapkan 2 argumen (jalur, base64)")
		}
		path := fmt.Sprint(args[0])
		data, err := base64.StdEncoding.DecodeString(fmt.Sprint(args[1]))
		if err != nil {
			return false, err
		}
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if mkErr := os.MkdirAll(dir, 0755); mkErr != nil {
				return false, mkErr
			}
		}
		err = os.WriteFile(path, data, 0644)
		return err == nil, err
	})

	registerModule(m)
}

func initWaktu() {
	m := &Module{
		Name:    "waktu",
		Members: make(map[string]interface{}),
	}

	m.Members["sekarang"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return time.Now().Unix(), nil
	})

	m.Members["sekarang_mili"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return time.Now().UnixMilli(), nil
	})

	m.Members["tanggal"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		format := "2006-01-02 15:04:05"
		if len(args) > 0 {
			format = fmt.Sprint(args[0])
		}
		return time.Now().Format(format), nil
	})

	m.Members["tunggu"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("waktu.tunggu mengharapkan durasi milidetik")
		}
		ms := toInt(args[0])
		time.Sleep(time.Duration(ms) * time.Millisecond)
		return nil, nil
	})

	registerModule(m)
}

func initSistem() {
	m := &Module{
		Name:    "sistem",
		Members: make(map[string]interface{}),
	}

	m.Members["nama_os"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return runtime.GOOS, nil
	})

	m.Members["arsitektur"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return runtime.GOARCH, nil
	})

	m.Members["baca_lingkungan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", nil
		}
		return os.Getenv(fmt.Sprint(args[0])), nil
	})
	m.Members["lingkungan"] = m.Members["baca_lingkungan"]

	m.Members["argumen"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		res := make([]interface{}, len(CLIArgs))
		for i, a := range CLIArgs {
			res[i] = a
		}
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	m.Members["keluar"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		code := 0
		if len(args) > 0 {
			code = int(toInt(args[0]))
		}
		os.Exit(code)
		return nil, nil
	})

	m.Members["tanya"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) > 0 {
			fmt.Print(fmt.Sprint(args[0]))
		}
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return "", err
		}
		return strings.TrimRight(input, "\r\n"), nil
	})

	registerModule(m)
}

func initJSON() {
	m := &Module{
		Name:    "json",
		Members: make(map[string]interface{}),
	}

	m.Members["urai"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("json.urai mengharapkan 1 argumen string JSON")
		}
		var parsed interface{}
		err := json.Unmarshal([]byte(fmt.Sprint(args[0])), &parsed)
		if err != nil {
			return nil, fmt.Errorf("format JSON tidak valid: %w", err)
		}
		return parsed, nil
	})

	m.Members["susun"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("json.susun mengharapkan 1 argumen data")
		}
		b, err := json.Marshal(args[0])
		if err != nil {
			return "", err
		}
		return string(b), nil
	})

	m.Members["cantik"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("json.cantik mengharapkan 1 argumen data")
		}
		b, err := json.MarshalIndent(args[0], "", "  ")
		if err != nil {
			return "", err
		}
		return string(b), nil
	})

	m.Members["valid"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, nil
		}
		var js json.RawMessage
		return json.Unmarshal([]byte(fmt.Sprint(args[0])), &js) == nil, nil
	})

	registerModule(m)
}

func initJaringan() {
	m := &Module{
		Name:    "jaringan",
		Members: make(map[string]interface{}),
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}

	m.Members["ambil"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("jaringan.ambil mengharapkan 1 argumen URL")
		}
		url := fmt.Sprint(args[0])
		resp, err := httpClient.Get(url)
		if err != nil {
			return "", fmt.Errorf("gagal HTTP GET '%s': %w", url, err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		return string(body), nil
	})

	m.Members["status_kode"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("jaringan.status_kode mengharapkan 1 argumen URL")
		}
		url := fmt.Sprint(args[0])
		resp, err := httpClient.Get(url)
		if err != nil {
			return int64(0), err
		}
		defer resp.Body.Close()
		return int64(resp.StatusCode), nil
	})

	m.Members["kirim"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return "", fmt.Errorf("jaringan.kirim mengharapkan 2 argumen (URL, data_teks)")
		}
		url := fmt.Sprint(args[0])
		data := fmt.Sprint(args[1])
		resp, err := httpClient.Post(url, "application/json", bytes.NewBufferString(data))
		if err != nil {
			return "", fmt.Errorf("gagal HTTP POST '%s': %w", url, err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		return string(body), nil
	})

	m.Members["layani"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("jaringan.layani mengharapkan 2 argumen: port dan fungsi penangan")
		}
		port := toInt(args[0])
		handlerFn, ok := args[1].(func(...interface{}) interface{})
		if !ok {
			return false, fmt.Errorf("argumen kedua harus berupa fungsi penangan")
		}

		mux := http.NewServeMux()
		isProduksi := strings.EqualFold(os.Getenv("GARUDAKU_LINGKUNGAN"), "produksi") || strings.EqualFold(os.Getenv("LINGKUNGAN"), "produksi")
		if !isProduksi {
			if envBytes, err := os.ReadFile(".env"); err == nil {
				for _, line := range strings.Split(string(envBytes), "\n") {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, "LINGKUNGAN=") {
						val := strings.TrimSpace(strings.TrimPrefix(trimmed, "LINGKUNGAN="))
						if strings.EqualFold(val, "produksi") {
							isProduksi = true
						}
					}
				}
			}
		}
		liveReloadAktif := os.Getenv("GARUDAKU_UI_MODE") == "" && !isProduksi
		computeDevStamp := func() int64 {
			var latest int64
			for _, dir := range []string{"tampilan", "publik", filepath.Join("sumber", "tampilan")} {
				if info, err := os.Stat(dir); err == nil && info.IsDir() {
					_ = filepath.Walk(dir, func(p string, fi os.FileInfo, walkErr error) error {
						if walkErr != nil || fi.IsDir() {
							return nil
						}
						t := fi.ModTime().UnixNano()
						if t > latest {
							latest = t
						}
						return nil
					})
				}
			}
			return latest
		}
		if liveReloadAktif {
			mux.HandleFunc("/__garudaku_livereload", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				fmt.Fprintf(w, `{"v":"%d"}`, computeDevStamp())
			})
		}

		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			formulirMap := make(map[string]interface{})
			berkasMap := make(map[string]interface{})
			bodyStr := ""
			ct := strings.ToLower(r.Header.Get("Content-Type"))
			if strings.HasPrefix(ct, "multipart/form-data") {
				if err := r.ParseMultipartForm(32 << 20); err == nil && r.MultipartForm != nil {
					for k, vals := range r.MultipartForm.Value {
						if len(vals) > 0 {
							formulirMap[k] = vals[0]
						}
					}
					for k, fhs := range r.MultipartForm.File {
						if len(fhs) > 0 {
							fh := fhs[0]
							if f, err := fh.Open(); err == nil {
								fBytes, _ := io.ReadAll(f)
								_ = f.Close()
								berkasMap[k] = map[string]interface{}{
									"namafile":      filepath.Base(fh.Filename),
									"ukuran":        fh.Size,
									"konten_base64": base64.StdEncoding.EncodeToString(fBytes),
								}
							}
						}
					}
				}
			} else {
				bodyBytes, _ := io.ReadAll(r.Body)
				bodyStr = string(bodyBytes)
			}

			kueriMap := make(map[string]interface{})
			for k, v := range r.URL.Query() {
				if len(v) == 1 {
					kueriMap[k] = v[0]
				} else {
					var s []interface{}
					for _, item := range v {
						s = append(s, item)
					}
					kueriMap[k] = s
				}
			}

			headerMap := make(map[string]interface{})
			for hk, hv := range r.Header {
				if len(hv) > 0 {
					headerMap[strings.ToLower(hk)] = strings.Join(hv, "; ")
				}
			}

			reqMap := map[string]interface{}{
				"rute":          r.URL.Path,
				"metode":        r.Method,
				"badan":         bodyStr,
				"kueri":         kueriMap,
				"header":        headerMap,
				"formulir":      formulirMap,
				"berkas":        berkasMap,
				"jalur_lengkap": r.URL.RequestURI(),
			}

			res := handlerFn(r.URL.Path, reqMap)

			if resMap, isMap := res.(map[string]interface{}); isMap {
				status := http.StatusOK
				if s, exists := resMap["status"]; exists {
					parsed := int(toInt(s))
					if parsed >= 100 && parsed <= 599 {
						status = parsed
					}
				}
				tipeKonten := "application/json; charset=utf-8"
				if ct, exists := resMap["tipe_konten"]; exists {
					tipeKonten = fmt.Sprint(ct)
				}
				w.Header().Set("Content-Type", tipeKonten)
				if liveReloadAktif {
					w.Header().Set("Cache-Control", "no-store")
				}
				if hMap, hasHeaders := resMap["header"].(map[string]interface{}); hasHeaders {
					for hk, hv := range hMap {
						w.Header().Set(hk, fmt.Sprint(hv))
					}
				}
				w.WriteHeader(status)
				badan := ""
				if b, exists := resMap["badan"]; exists {
					badan = fmt.Sprint(b)
				} else if b, exists := resMap["isi"]; exists {
					badan = fmt.Sprint(b)
				}
				if liveReloadAktif && status == http.StatusOK && strings.Contains(strings.ToLower(tipeKonten), "text/html") && strings.Contains(badan, "</body>") {
					liveScript := `<script>(function(){var v=null;setInterval(function(){fetch("/__garudaku_livereload",{cache:"no-store"}).then(function(r){return r.json()}).then(function(d){if(v===null){v=d.v}else if(d.v&&d.v!==v){location.reload()}}).catch(function(){})},600);})();</script></body>`
					badan = strings.Replace(badan, "</body>", liveScript, 1)
				}
				w.Write([]byte(badan))
				return
			}

			resStr := fmt.Sprint(res)
			trimmed := strings.TrimSpace(resStr)
			if strings.HasPrefix(trimmed, "<") || strings.HasPrefix(strings.ToLower(trimmed), "<!doctype") {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
			} else if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
				(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
			} else {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			}

			w.WriteHeader(http.StatusOK)
			w.Write([]byte(resStr))
		})

		addr := fmt.Sprintf(":%d", port)
		server := &http.Server{
			Addr:    addr,
			Handler: mux,
		}

		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			return false, err
		}
		return true, nil
	})

	m.Members["layani_statis"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("jaringan.layani_statis mengharapkan 2 argumen: port dan folder")
		}
		port := toInt(args[0])
		folder := fmt.Sprint(args[1])
		fs := http.FileServer(http.Dir(folder))
		addr := fmt.Sprintf(":%d", port)
		server := &http.Server{
			Addr:    addr,
			Handler: fs,
		}
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			return false, err
		}
		return true, nil
	})

	// layani_aman(port, [cert, key,] handler) -> Logika (HTTPS Server)
	m.Members["layani_aman"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("jaringan.layani_aman mengharapkan minimal 2 argumen: port dan penangan")
		}
		port := toInt(args[0])

		var certFile, keyFile string
		var handlerArg interface{}

		if len(args) == 2 {
			certFile = "otomatis"
			keyFile = "otomatis"
			handlerArg = args[1]
		} else if len(args) >= 4 {
			certFile = fmt.Sprint(args[1])
			keyFile = fmt.Sprint(args[2])
			handlerArg = args[3]
		} else {
			handlerArg = args[1]
		}

		handlerFn, ok := handlerArg.(func(...interface{}) interface{})
		if !ok {
			return false, fmt.Errorf("penangan HTTPS harus berupa fungsi callback")
		}

		mux := http.NewServeMux()
		isProduksi := strings.EqualFold(os.Getenv("GARUDAKU_LINGKUNGAN"), "produksi") || strings.EqualFold(os.Getenv("LINGKUNGAN"), "produksi")
		if !isProduksi {
			if envBytes, err := os.ReadFile(".env"); err == nil {
				for _, line := range strings.Split(string(envBytes), "\n") {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, "LINGKUNGAN=") {
						val := strings.TrimSpace(strings.TrimPrefix(trimmed, "LINGKUNGAN="))
						if strings.EqualFold(val, "produksi") {
							isProduksi = true
						}
					}
				}
			}
		}
		liveReloadAktif := os.Getenv("GARUDAKU_UI_MODE") == "" && !isProduksi
		computeDevStamp := func() int64 {
			var latest int64
			for _, dir := range []string{"tampilan", "publik", filepath.Join("sumber", "tampilan")} {
				if info, err := os.Stat(dir); err == nil && info.IsDir() {
					_ = filepath.Walk(dir, func(p string, fi os.FileInfo, walkErr error) error {
						if walkErr != nil || fi.IsDir() {
							return nil
						}
						t := fi.ModTime().UnixNano()
						if t > latest {
							latest = t
						}
						return nil
					})
				}
			}
			return latest
		}
		if liveReloadAktif {
			mux.HandleFunc("/__garudaku_livereload", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				fmt.Fprintf(w, `{"v":"%d"}`, computeDevStamp())
			})
		}

		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			formulirMap := make(map[string]interface{})
			berkasMap := make(map[string]interface{})
			bodyStr := ""
			ct := strings.ToLower(r.Header.Get("Content-Type"))
			if strings.HasPrefix(ct, "multipart/form-data") {
				if err := r.ParseMultipartForm(32 << 20); err == nil && r.MultipartForm != nil {
					for k, vals := range r.MultipartForm.Value {
						if len(vals) > 0 {
							formulirMap[k] = vals[0]
						}
					}
					for k, fhs := range r.MultipartForm.File {
						if len(fhs) > 0 {
							fh := fhs[0]
							if f, err := fh.Open(); err == nil {
								fBytes, _ := io.ReadAll(f)
								_ = f.Close()
								berkasMap[k] = map[string]interface{}{
									"namafile":      filepath.Base(fh.Filename),
									"ukuran":        fh.Size,
									"konten_base64": base64.StdEncoding.EncodeToString(fBytes),
								}
							}
						}
					}
				}
			} else {
				bodyBytes, _ := io.ReadAll(r.Body)
				bodyStr = string(bodyBytes)
			}
			reqMap := map[string]interface{}{
				"rute":          r.URL.Path,
				"metode":        r.Method,
				"badan":         bodyStr,
				"jalur_lengkap": r.URL.RequestURI(),
				"aman":          true,
			}
			res := handlerFn(r.URL.Path, reqMap)
			resStr := fmt.Sprint(res)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(resStr))
		})

		addr := fmt.Sprintf(":%d", port)
		server := &http.Server{
			Addr:    addr,
			Handler: mux,
		}

		if certFile == "otomatis" || certFile == "" {
			tlsCert, err := generateSelfSignedCert()
			if err != nil {
				return false, fmt.Errorf("gagal membuat sertifikat TLS mandiri: %w", err)
			}
			server.TLSConfig = &tls.Config{
				Certificates: []tls.Certificate{tlsCert},
			}
			err = server.ListenAndServeTLS("", "")
			if err != nil && err != http.ErrServerClosed {
				return false, err
			}
			return true, nil
		}

		err := server.ListenAndServeTLS(certFile, keyFile)
		if err != nil && err != http.ErrServerClosed {
			return false, err
		}
		return true, nil
	})

	// layani_soket(port, handler) -> Logika (WebSocket Server RFC 6455)
	m.Members["layani_soket"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("jaringan.layani_soket mengharapkan 2 argumen: port dan penangan soket")
		}
		port := toInt(args[0])
		handlerFn, ok := args[1].(func(...interface{}) interface{})
		if !ok {
			return false, fmt.Errorf("argumen kedua harus berupa fungsi penangan soket")
		}

		mux := http.NewServeMux()
		isProduksi := strings.EqualFold(os.Getenv("GARUDAKU_LINGKUNGAN"), "produksi") || strings.EqualFold(os.Getenv("LINGKUNGAN"), "produksi")
		if !isProduksi {
			if envBytes, err := os.ReadFile(".env"); err == nil {
				for _, line := range strings.Split(string(envBytes), "\n") {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, "LINGKUNGAN=") {
						val := strings.TrimSpace(strings.TrimPrefix(trimmed, "LINGKUNGAN="))
						if strings.EqualFold(val, "produksi") {
							isProduksi = true
						}
					}
				}
			}
		}
		liveReloadAktif := os.Getenv("GARUDAKU_UI_MODE") == "" && !isProduksi
		computeDevStamp := func() int64 {
			var latest int64
			for _, dir := range []string{"tampilan", "publik", filepath.Join("sumber", "tampilan")} {
				if info, err := os.Stat(dir); err == nil && info.IsDir() {
					_ = filepath.Walk(dir, func(p string, fi os.FileInfo, walkErr error) error {
						if walkErr != nil || fi.IsDir() {
							return nil
						}
						t := fi.ModTime().UnixNano()
						if t > latest {
							latest = t
						}
						return nil
					})
				}
			}
			return latest
		}
		if liveReloadAktif {
			mux.HandleFunc("/__garudaku_livereload", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				fmt.Fprintf(w, `{"v":"%d"}`, computeDevStamp())
			})
		}

		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.ToLower(r.Header.Get("Upgrade")) != "websocket" {
				http.Error(w, "Protokol harus WebSocket", http.StatusBadRequest)
				return
			}

			key := r.Header.Get("Sec-WebSocket-Key")
			if key == "" {
				http.Error(w, "Header Sec-WebSocket-Key tidak ditemukan", http.StatusBadRequest)
				return
			}

			h := sha1.New()
			h.Write([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
			acceptKey := base64.StdEncoding.EncodeToString(h.Sum(nil))

			hj, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "Hijacking tidak didukung", http.StatusInternalServerError)
				return
			}
			conn, buf, err := hj.Hijack()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer conn.Close()

			buf.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
			buf.WriteString("Upgrade: websocket\r\n")
			buf.WriteString("Connection: Upgrade\r\n")
			buf.WriteString("Sec-WebSocket-Accept: " + acceptKey + "\r\n\r\n")
			buf.Flush()

			koneksiMap := map[string]interface{}{}
			koneksiMap["kirim"] = BuiltinFunction(func(cArgs []interface{}) (interface{}, error) {
				if len(cArgs) < 1 {
					return false, fmt.Errorf("kirim membutuhkan pesan teks")
				}
				pesan := fmt.Sprint(cArgs[0])
				data := []byte(pesan)
				var frame []byte
				frame = append(frame, 0x81) // Text frame
				length := len(data)
				if length <= 125 {
					frame = append(frame, byte(length))
				} else if length <= 65535 {
					frame = append(frame, 126, byte(length>>8), byte(length&0xFF))
				} else {
					frame = append(frame, 127)
					for i := 7; i >= 0; i-- {
						frame = append(frame, byte((length>>(i*8))&0xFF))
					}
				}
				frame = append(frame, data...)
				_, wErr := conn.Write(frame)
				return wErr == nil, wErr
			})

			koneksiMap["baca"] = BuiltinFunction(func(cArgs []interface{}) (interface{}, error) {
				header := make([]byte, 2)
				_, rErr := io.ReadFull(conn, header)
				if rErr != nil {
					return "", rErr
				}
				mask := (header[1] & 0x80) != 0
				length := int(header[1] & 0x7F)
				if length == 126 {
					ext := make([]byte, 2)
					io.ReadFull(conn, ext)
					length = int(ext[0])<<8 | int(ext[1])
				} else if length == 127 {
					ext := make([]byte, 8)
					io.ReadFull(conn, ext)
					length = 0
					for _, b := range ext {
						length = (length << 8) | int(b)
					}
				}
				var maskKey []byte
				if mask {
					maskKey = make([]byte, 4)
					io.ReadFull(conn, maskKey)
				}
				payload := make([]byte, length)
				_, rErr = io.ReadFull(conn, payload)
				if rErr != nil {
					return "", rErr
				}
				if mask {
					for i := 0; i < length; i++ {
						payload[i] ^= maskKey[i%4]
					}
				}
				return string(payload), nil
			})

			koneksiMap["tutup"] = BuiltinFunction(func(cArgs []interface{}) (interface{}, error) {
				_ = conn.Close()
				return true, nil
			})

			handlerFn(koneksiMap)
		})

		server := &http.Server{
			Addr:    fmt.Sprintf(":%d", port),
			Handler: mux,
		}
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			return false, err
		}
		return true, nil
	})

	registerModule(m)
}

func generateSelfSignedCert() (tls.Certificate, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(365 * 24 * time.Hour)

	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return tls.Certificate{}, err
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Garudaku Mandiri"},
			CommonName:   "localhost",
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		DNSNames:              []string{"localhost"},
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, err
	}

	return tls.Certificate{
		Certificate: [][]byte{derBytes},
		PrivateKey:  priv,
	}, nil
}

func initDaftar() {
	m := &Module{
		Name:    "daftar",
		Members: make(map[string]interface{}),
	}

	// panjang(d) -> Bilangan
	m.Members["panjang"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("daftar.panjang mengharapkan 1 argumen daftar")
		}
		list := toSlice(args[0])
		return int64(len(list)), nil
	})

	// tambah(d, elemen) -> Daftar
	m.Members["tambah"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("daftar.tambah mengharapkan 2 argumen: daftar dan elemen")
		}
		list := toSlice(args[0])
		list = append(list, args[1])
		return list, nil
	})

	// ambil(d, indeks) -> Elemen
	m.Members["ambil"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("daftar.ambil mengharapkan 2 argumen: daftar dan indeks")
		}
		list := toSlice(args[0])
		idx := int(toInt(args[1]))
		if idx < 0 || idx >= len(list) {
			return nil, fmt.Errorf("indeks daftar di luar batas: %d", idx)
		}
		return list[idx], nil
	})

	// sisip(d, indeks, elemen) -> Daftar
	m.Members["sisip"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 3 {
			return nil, fmt.Errorf("daftar.sisip mengharapkan 3 argumen: daftar, indeks, elemen")
		}
		list := toSlice(args[0])
		idx := int(toInt(args[1]))
		elem := args[2]
		if idx < 0 {
			idx = 0
		}
		if idx > len(list) {
			idx = len(list)
		}
		res := make([]interface{}, 0, len(list)+1)
		res = append(res, list[:idx]...)
		res = append(res, elem)
		res = append(res, list[idx:]...)
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// hapus(d, indeks) -> Daftar
	m.Members["hapus"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("daftar.hapus mengharapkan 2 argumen: daftar dan indeks")
		}
		list := toSlice(args[0])
		idx := int(toInt(args[1]))
		if idx < 0 || idx >= len(list) {
			return list, nil
		}
		res := append(list[:idx], list[idx+1:]...)
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// apakah_mengandung(d, elemen) -> Logika
	m.Members["apakah_mengandung"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, nil
		}
		list := toSlice(args[0])
		targetStr := fmt.Sprint(args[1])
		for _, el := range list {
			if fmt.Sprint(el) == targetStr {
				return true, nil
			}
		}
		return false, nil
	})

	// gabung(d, pemisah) -> Teks
	m.Members["gabung"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", nil
		}
		list := toSlice(args[0])
		sep := ", "
		if len(args) > 1 {
			sep = fmt.Sprint(args[1])
		}
		var parts []string
		for _, el := range list {
			parts = append(parts, fmt.Sprint(el))
		}
		return strings.Join(parts, sep), nil
	})

	// balik(d) -> Daftar
	m.Members["balik"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return []interface{}{}, nil
		}
		list := toSlice(args[0])
		n := len(list)
		res := make([]interface{}, n)
		for i, el := range list {
			res[n-1-i] = el
		}
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// urutkan(d) -> Daftar
	m.Members["urutkan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return []interface{}{}, nil
		}
		list := toSlice(args[0])
		res := make([]interface{}, len(list))
		copy(res, list)

		allNumbers := true
		for _, el := range res {
			switch el.(type) {
			case int64, int, float64:
			default:
				allNumbers = false
			}
		}

		if allNumbers {
			sort.Slice(res, func(i, j int) bool {
				return toFloat(res[i]) < toFloat(res[j])
			})
		} else {
			sort.Slice(res, func(i, j int) bool {
				return fmt.Sprint(res[i]) < fmt.Sprint(res[j])
			})
		}

		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// petakan(d, fungsi_ubah) -> Daftar
	m.Members["petakan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("daftar.petakan mengharapkan 2 argumen: daftar dan fungsi pemetaan")
		}
		list := toSlice(args[0])
		fn, ok := args[1].(func(...interface{}) interface{})
		if !ok {
			return nil, fmt.Errorf("argumen kedua harus berupa fungsi")
		}
		res := make([]interface{}, len(list))
		for i, item := range list {
			res[i] = fn(item)
		}
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// saring(d, fungsi_kondisi) -> Daftar
	m.Members["saring"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("daftar.saring mengharapkan 2 argumen: daftar dan fungsi penyaring")
		}
		list := toSlice(args[0])
		fn, ok := args[1].(func(...interface{}) interface{})
		if !ok {
			return nil, fmt.Errorf("argumen kedua harus berupa fungsi")
		}
		var res []interface{}
		for _, item := range list {
			cond := fn(item)
			if b, isBool := cond.(bool); isBool && b {
				res = append(res, item)
			}
		}
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// lipat(d, fungsi_reduksi, nilai_awal) -> interface{}
	m.Members["lipat"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 3 {
			return nil, fmt.Errorf("daftar.lipat mengharapkan 3 argumen: daftar, fungsi akumulator, nilai_awal")
		}
		list := toSlice(args[0])
		fn, ok := args[1].(func(...interface{}) interface{})
		if !ok {
			return nil, fmt.Errorf("argumen kedua harus berupa fungsi")
		}
		acc := args[2]
		for _, item := range list {
			acc = fn(acc, item)
		}
		return acc, nil
	})

	registerModule(m)
}

func initPeta() {
	m := &Module{
		Name:    "peta",
		Members: make(map[string]interface{}),
	}

	// ukuran(p) -> Bilangan
	m.Members["ukuran"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), nil
		}
		p := toMap(args[0])
		return int64(len(p)), nil
	})

	// kunci(p) -> Daftar<Teks>
	m.Members["kunci"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return []interface{}{}, nil
		}
		p := toMap(args[0])
		var keys []interface{}
		for k := range p {
			keys = append(keys, k)
		}
		return keys, nil
	})

	// nilai(p) -> Daftar
	m.Members["nilai"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return []interface{}{}, nil
		}
		p := toMap(args[0])
		var vals []interface{}
		for _, v := range p {
			vals = append(vals, v)
		}
		return vals, nil
	})

	// apakah_ada(p, kunci) -> Logika
	m.Members["apakah_ada"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, nil
		}
		p := toMap(args[0])
		key := fmt.Sprint(args[1])
		_, exists := p[key]
		return exists, nil
	})

	// hapus(p, kunci) -> Peta
	m.Members["hapus"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return toMap(args[0]), nil
		}
		p := toMap(args[0])
		key := fmt.Sprint(args[1])
		delete(p, key)
		return p, nil
	})

	// pasang(p, kunci, nilai) -> Peta
	m.Members["pasang"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 3 {
			return nil, fmt.Errorf("peta.pasang mengharapkan 3 argumen: peta, kunci, nilai")
		}
		p := toMap(args[0])
		key := fmt.Sprint(args[1])
		p[key] = args[2]
		return p, nil
	})

	// ambil(p, kunci) -> Nilai
	m.Members["ambil"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, nil
		}
		p := toMap(args[0])
		key := fmt.Sprint(args[1])
		return p[key], nil
	})

	registerModule(m)
}

func toSlice(val interface{}) []interface{} {
	if val == nil {
		return []interface{}{}
	}
	switch v := val.(type) {
	case []interface{}:
		return v
	case []string:
		res := make([]interface{}, len(v))
		for i, s := range v {
			res[i] = s
		}
		return res
	case []int64:
		res := make([]interface{}, len(v))
		for i, n := range v {
			res[i] = n
		}
		return res
	default:
		return []interface{}{}
	}
}

func toMap(val interface{}) map[string]interface{} {
	if val == nil {
		return make(map[string]interface{})
	}
	switch v := val.(type) {
	case map[string]interface{}:
		return v
	default:
		return make(map[string]interface{})
	}
}

func toFloat(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case int64:
		return float64(v)
	case int:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f
		}
		return 0.0
	default:
		return 0.0
	}
}

func toInt(val interface{}) int64 {
	switch v := val.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		clean := strings.TrimSpace(v)
		if i, err := strconv.ParseInt(clean, 10, 64); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(clean, 64); err == nil {
			return int64(f)
		}
		return 0
	default:
		return 0
	}
}

func initKripto() {
	m := &Module{
		Name:    "kripto",
		Members: make(map[string]interface{}),
	}

	// kripto.sha256(teks: Teks) -> Teks
	m.Members["sha256"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("kripto.sha256 membutuhkan 1 argumen teks")
		}
		data := fmt.Sprint(args[0])
		hash := sha256.Sum256([]byte(data))
		return hex.EncodeToString(hash[:]), nil
	})

	// kripto.sha512(teks: Teks) -> Teks
	m.Members["sha512"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("kripto.sha512 membutuhkan 1 argumen teks")
		}
		data := fmt.Sprint(args[0])
		hash := sha512.Sum512([]byte(data))
		return hex.EncodeToString(hash[:]), nil
	})

	// kripto.md5(teks: Teks) -> Teks
	m.Members["md5"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("kripto.md5 membutuhkan 1 argumen teks")
		}
		data := fmt.Sprint(args[0])
		hash := md5.Sum([]byte(data))
		return hex.EncodeToString(hash[:]), nil
	})

	// kripto.base64_enkode(teks: Teks) -> Teks
	m.Members["base64_enkode"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("kripto.base64_enkode membutuhkan 1 argumen teks")
		}
		data := fmt.Sprint(args[0])
		return base64.StdEncoding.EncodeToString([]byte(data)), nil
	})

	// kripto.base64_dekode(teks: Teks) -> Teks
	m.Members["base64_dekode"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("kripto.base64_dekode membutuhkan 1 argumen teks base64")
		}
		data := fmt.Sprint(args[0])
		decoded, err := base64.StdEncoding.DecodeString(data)
		if err != nil {
			return "", fmt.Errorf("format base64 tidak valid: %v", err)
		}
		return string(decoded), nil
	})

	// kripto.uuid() -> Teks (UUID v4 RFC 4122)
	m.Members["uuid"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		var u [16]byte
		_, err := rand.Read(u[:])
		if err != nil {
			return "", fmt.Errorf("gagal menghasilkan uuid: %v", err)
		}
		u[6] = (u[6] & 0x0f) | 0x40 // versi 4
		u[8] = (u[8] & 0x3f) | 0x80 // varian 10
		uuidStr := fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
		return uuidStr, nil
	})

	// kripto.acak_angka(min, max) -> Bilangan
	m.Members["acak_angka"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return int64(0), fmt.Errorf("kripto.acak_angka membutuhkan 2 argumen: min, max")
		}
		minVal := toInt(args[0])
		maxVal := toInt(args[1])
		if minVal >= maxVal {
			return minVal, nil
		}
		diff := maxVal - minVal + 1
		var b [8]byte
		rand.Read(b[:])
		n := int64(b[0]) | (int64(b[1]) << 8) | (int64(b[2]) << 16) | (int64(b[3]) << 24) |
			(int64(b[4]) << 32) | (int64(b[5]) << 40) | (int64(b[6]) << 48) | ((int64(b[7]) & 0x7f) << 56)
		res := minVal + (n % diff)
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// kripto.acak_teks(panjang: Bilangan) -> Teks
	m.Members["acak_teks"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		panjang := 16
		if len(args) >= 1 {
			panjang = int(toInt(args[0]))
			if panjang <= 0 {
				panjang = 16
			}
		}
		const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		bytesData := make([]byte, panjang)
		rand.Read(bytesData)
		for i := 0; i < panjang; i++ {
			bytesData[i] = charset[int(bytesData[i])%len(charset)]
		}
		return string(bytesData), nil
	})

	registerModule(m)
}

func initTemplat() {
	m := &Module{
		Name:    "templat",
		Members: make(map[string]interface{}),
	}

	renderFn := func(tmpl string, data map[string]interface{}) string {
		re := regexp.MustCompile(`(?:\{\{|\{)\s*([a-zA-Z0-9_\.]+)\s*(?:\}\}|\})`)
		return re.ReplaceAllStringFunc(tmpl, func(match string) string {
			inner := strings.Trim(match, "{}")
			key := strings.TrimSpace(inner)
			parts := strings.Split(key, ".")
			var cur interface{} = data
			for _, p := range parts {
				if curMap, ok := cur.(map[string]interface{}); ok {
					cur = curMap[p]
				} else {
					return match
				}
			}
			if cur == nil {
				return ""
			}
			return fmt.Sprint(cur)
		})
	}

	// templat.render(teks_templat, data_peta) -> Teks
	m.Members["render"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return "", fmt.Errorf("templat.render membutuhkan 2 argumen: teks_templat dan data")
		}
		tmpl := fmt.Sprint(args[0])
		data, ok := args[1].(map[string]interface{})
		if !ok {
			return tmpl, nil
		}
		return renderFn(tmpl, data), nil
	})

	// templat.render_berkas(jalur, data_peta) -> Teks
	m.Members["render_berkas"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return "", fmt.Errorf("templat.render_berkas membutuhkan 2 argumen: jalur_berkas dan data")
		}
		path := fmt.Sprint(args[0])
		content, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("gagal membaca templat '%s': %w", path, err)
		}
		data, ok := args[1].(map[string]interface{})
		if !ok {
			return string(content), nil
		}
		return renderFn(string(content), data), nil
	})

	registerModule(m)
}

var (
	dbMutex sync.RWMutex
	dbStore = make(map[string]interface{})
	dbPath  = "garuda.db"
	dbOpen  = false
)

func flushDB() error {
	if !dbOpen {
		return nil
	}
	bytesData, err := json.MarshalIndent(dbStore, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dbPath, bytesData, 0644)
}

func initBasisData() {
	m := &Module{
		Name:    "basisdata",
		Members: make(map[string]interface{}),
	}

	// basisdata.buka(jalur_berkas) -> Logika
	m.Members["buka"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		path := "garuda.db"
		if len(args) >= 1 && fmt.Sprint(args[0]) != "" {
			path = fmt.Sprint(args[0])
		}
		dbMutex.Lock()
		defer dbMutex.Unlock()
		dbPath = path
		dbStore = make(map[string]interface{})
		dbOpen = true

		if content, err := os.ReadFile(dbPath); err == nil {
			_ = json.Unmarshal(content, &dbStore)
		}
		return true, nil
	})

	// basisdata.simpan(kunci, nilai) -> Logika
	m.Members["simpan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("basisdata.simpan membutuhkan 2 argumen: kunci dan nilai")
		}
		kunci := fmt.Sprint(args[0])
		nilai := args[1]

		dbMutex.Lock()
		defer dbMutex.Unlock()
		if !dbOpen {
			dbOpen = true
			dbPath = "garuda.db"
		}
		dbStore[kunci] = nilai
		err := flushDB()
		if err != nil {
			return false, err
		}
		return true, nil
	})

	// basisdata.ambil(kunci) -> interface{}
	m.Members["ambil"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("basisdata.ambil membutuhkan 1 argumen kunci")
		}
		kunci := fmt.Sprint(args[0])
		dbMutex.RLock()
		defer dbMutex.RUnlock()
		val, exists := dbStore[kunci]
		if !exists {
			return nil, nil
		}
		return val, nil
	})

	// basisdata.apakah_ada(kunci) -> Logika
	m.Members["apakah_ada"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, nil
		}
		kunci := fmt.Sprint(args[0])
		dbMutex.RLock()
		defer dbMutex.RUnlock()
		_, exists := dbStore[kunci]
		return exists, nil
	})

	// basisdata.hapus(kunci) -> Logika
	m.Members["hapus"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, nil
		}
		kunci := fmt.Sprint(args[0])
		dbMutex.Lock()
		defer dbMutex.Unlock()
		delete(dbStore, kunci)
		_ = flushDB()
		return true, nil
	})

	// basisdata.semua() -> Peta
	m.Members["semua"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		dbMutex.RLock()
		defer dbMutex.RUnlock()
		res := make(map[string]interface{})
		for k, v := range dbStore {
			res[k] = v
		}
		return res, nil
	})
	m.Members["pisah"] = m.Members["pisahkan"]

	// basisdata.tutup() -> Logika
	m.Members["tutup"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		dbMutex.Lock()
		defer dbMutex.Unlock()
		_ = flushDB()
		dbOpen = false
		dbStore = make(map[string]interface{})
		return true, nil
	})

	registerModule(m)
}

func initTerminal() {
	m := &Module{
		Name:    "terminal",
		Members: make(map[string]interface{}),
	}

	colorCodes := map[string]string{
		"hitam":   "\033[30m",
		"merah":   "\033[31m",
		"hijau":   "\033[32m",
		"kuning":  "\033[33m",
		"biru":    "\033[34m",
		"ungu":    "\033[35m",
		"sian":    "\033[36m",
		"putih":   "\033[37m",
		"abu":     "\033[90m",
		"tebal":   "\033[1m",
		"miring":  "\033[3m",
		"garis":   "\033[4m",
	}

	// terminal.warna(nama_warna, teks) -> Teks
	m.Members["warna"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return "", fmt.Errorf("terminal.warna membutuhkan 2 argumen: nama_warna dan teks")
		}
		warna := strings.ToLower(fmt.Sprint(args[0]))
		teks := fmt.Sprint(args[1])
		code, exists := colorCodes[warna]
		if !exists {
			return teks, nil
		}
		return code + teks + "\033[0m", nil
	})

	// terminal.cetak_warna(nama_warna, teks)
	m.Members["cetak_warna"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, nil
		}
		warna := strings.ToLower(fmt.Sprint(args[0]))
		teks := fmt.Sprint(args[1])
		code, exists := colorCodes[warna]
		if exists {
			fmt.Println(code + teks + "\033[0m")
		} else {
			fmt.Println(teks)
		}
		return nil, nil
	})

	// terminal.tebal(teks) -> Teks
	m.Members["tebal"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", nil
		}
		return "\033[1m" + fmt.Sprint(args[0]) + "\033[0m", nil
	})

	// terminal.garis_bawah(teks) -> Teks
	m.Members["garis_bawah"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return "", nil
		}
		return "\033[4m" + fmt.Sprint(args[0]) + "\033[0m", nil
	})

	// terminal.bersihkan()
	m.Members["bersihkan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		fmt.Print("\033[H\033[2J")
		return true, nil
	})

	registerModule(m)
}

func initArsip() {
	m := &Module{
		Name:    "arsip",
		Members: make(map[string]interface{}),
	}

	// arsip.kompres_zip(jalur_sumber, jalur_zip) -> Logika
	m.Members["kompres_zip"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("arsip.kompres_zip membutuhkan 2 argumen: jalur_sumber dan jalur_zip")
		}
		source := fmt.Sprint(args[0])
		targetZip := fmt.Sprint(args[1])

		zipFile, err := os.Create(targetZip)
		if err != nil {
			return false, err
		}
		defer zipFile.Close()

		archive := zip.NewWriter(zipFile)
		defer archive.Close()

		info, err := os.Stat(source)
		if err != nil {
			return false, err
		}

		var baseDir string
		if info.IsDir() {
			baseDir = filepath.Clean(source)
		}

		err = filepath.Walk(source, func(path string, f os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			var relPath string
			if baseDir != "" {
				relPath, err = filepath.Rel(baseDir, path)
				if err != nil {
					return err
				}
			} else {
				relPath = filepath.Base(path)
			}

			if relPath == "." {
				return nil
			}

			header, err := zip.FileInfoHeader(f)
			if err != nil {
				return err
			}
			header.Name = filepath.ToSlash(relPath)
			if f.IsDir() {
				header.Name += "/"
			} else {
				header.Method = zip.Deflate
			}

			writer, err := archive.CreateHeader(header)
			if err != nil {
				return err
			}

			if !f.IsDir() {
				file, err := os.Open(path)
				if err != nil {
					return err
				}
				defer file.Close()
				_, err = io.Copy(writer, file)
				return err
			}
			return nil
		})

		if err != nil {
			return false, err
		}
		return true, nil
	})

	// arsip.ekstrak_zip(jalur_zip, folder_tujuan) -> Logika
	m.Members["ekstrak_zip"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return false, fmt.Errorf("arsip.ekstrak_zip membutuhkan 2 argumen: jalur_zip dan folder_tujuan")
		}
		srcZip := fmt.Sprint(args[0])
		destDir := fmt.Sprint(args[1])

		r, err := zip.OpenReader(srcZip)
		if err != nil {
			return false, err
		}
		defer r.Close()

		for _, f := range r.File {
			fpath := filepath.Join(destDir, f.Name)
			if !strings.HasPrefix(filepath.Clean(fpath), filepath.Clean(destDir)) {
				return false, fmt.Errorf("jalur arsip tidak aman: %s", f.Name)
			}

			if f.FileInfo().IsDir() {
				os.MkdirAll(fpath, os.ModePerm)
				continue
			}

			if err = os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
				return false, err
			}

			outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
			if err != nil {
				return false, err
			}

			rc, err := f.Open()
			if err != nil {
				outFile.Close()
				return false, err
			}

			_, err = io.Copy(outFile, rc)
			outFile.Close()
			rc.Close()
			if err != nil {
				return false, err
			}
		}

		return true, nil
	})

	registerModule(m)
}
