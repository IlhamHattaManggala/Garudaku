package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/semantic"
	"garudaku/bootstrap/internal/stdlib"
)

// Request merepresentasikan format JSON-RPC 2.0 permintaan LSP.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response merepresentasikan format balasan JSON-RPC 2.0.
type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

// RPCError merepresentasikan galat JSON-RPC.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Notification merepresentasikan notifikasi satu arah JSON-RPC 2.0.
type Notification struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
}

// Position merepresentasikan posisi baris dan karakter dalam protokol LSP (0-indexed).
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range merepresentasikan rentang teks dalam dokumen.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// Diagnostic merepresentasikan tanda kesalahan kode dalam protokol LSP.
type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"` // 1: Error, 2: Warning, 3: Info
	Source   string `json:"source"`
	Message  string `json:"message"`
}

// CompletionItem merepresentasikan opsi autokomplesi kata.
type CompletionItem struct {
	Label         string `json:"label"`
	Kind          int    `json:"kind"` // 1: Text, 2: Method, 3: Function, 6: Variable, 7: Class, 14: Keyword
	Detail        string `json:"detail,omitempty"`
	Documentation string `json:"documentation,omitempty"`
	InsertText    string `json:"insertText,omitempty"`
}

// Hover merepresentasikan informasi dokumentasi saat kursor melayang di atas kata.
type Hover struct {
	Contents HoverContents `json:"contents"`
}

// HoverContents format teks markdown untuk hover.
type HoverContents struct {
	Kind  string `json:"kind"` // "markdown" atau "plaintext"
	Value string `json:"value"`
}

// Location merepresentasikan target lompat definisi.
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// Server adalah inti server Language Server Protocol Garudaku.
type Server struct {
	in     *bufio.Reader
	out    io.Writer
	mu     sync.Mutex
	docs   map[string]string // URI -> Text
	astMap map[string]*ast.Program
}

// NewServer membuat instance server LSP Garudaku.
func NewServer(in io.Reader, out io.Writer) *Server {
	return &Server{
		in:     bufio.NewReader(in),
		out:    out,
		docs:   make(map[string]string),
		astMap: make(map[string]*ast.Program),
	}
}

// Serve menjalankan loop utama penerima pesan JSON-RPC LSP.
func (s *Server) Serve() error {
	for {
		req, err := s.readMessage()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		s.handleRequest(req)
	}
}

func (s *Server) readMessage() (*Request, error) {
	contentLength := 0

	// 1. Baca header HTTP-style (Content-Length: ...)
	for {
		line, err := s.in.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			// Batas akhir header tercapai
			break
		}

		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			valStr := strings.TrimSpace(line[15:])
			n, err := strconv.Atoi(valStr)
			if err == nil {
				contentLength = n
			}
		}
	}

	if contentLength <= 0 {
		return nil, fmt.Errorf("pesan LSP tidak memiliki Content-Length valid")
	}

	// 2. Baca payload data JSON
	body := make([]byte, contentLength)
	_, err := io.ReadFull(s.in, body)
	if err != nil {
		return nil, err
	}

	var req Request
	err = json.Unmarshal(body, &req)
	if err != nil {
		return nil, err
	}

	return &req, nil
}

func (s *Server) sendResponse(id interface{}, result interface{}) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	s.sendMessage(resp)
}

func (s *Server) sendNotification(method string, params interface{}) {
	notif := Notification{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	}
	s.sendMessage(notif)
}

func (s *Server) sendMessage(msg interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(data))
	_, _ = s.out.Write([]byte(header))
	_, _ = s.out.Write(data)
}

func (s *Server) handleRequest(req *Request) {
	switch req.Method {
	case "initialize":
		result := map[string]interface{}{
			"capabilities": map[string]interface{}{
				"textDocumentSync": 1, // Full document sync
				"completionProvider": map[string]interface{}{
					"resolveProvider":   false,
					"triggerCharacters": []string{".", ":"},
				},
				"hoverProvider":      true,
				"definitionProvider": true,
			},
			"serverInfo": map[string]interface{}{
				"name":    "garudaku-lsp",
				"version": "1.0.0",
			},
		}
		s.sendResponse(req.ID, result)

	case "initialized":
		// Klien selesai inisialisasi, tidak perlu respons

	case "shutdown":
		s.sendResponse(req.ID, nil)

	case "textDocument/didOpen":
		var params struct {
			TextDocument struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"textDocument"`
		}
		if err := json.Unmarshal(req.Params, &params); err == nil {
			s.docs[params.TextDocument.URI] = params.TextDocument.Text
			s.validateAndPublish(params.TextDocument.URI, params.TextDocument.Text)
		}

	case "textDocument/didChange":
		var params struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Text string `json:"text"`
			} `json:"contentChanges"`
		}
		if err := json.Unmarshal(req.Params, &params); err == nil && len(params.ContentChanges) > 0 {
			newText := params.ContentChanges[0].Text
			s.docs[params.TextDocument.URI] = newText
			s.validateAndPublish(params.TextDocument.URI, newText)
		}

	case "textDocument/completion":
		var params struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position Position `json:"position"`
		}
		if err := json.Unmarshal(req.Params, &params); err == nil {
			items := s.provideCompletions(params.TextDocument.URI, params.Position)
			s.sendResponse(req.ID, items)
		} else {
			s.sendResponse(req.ID, []CompletionItem{})
		}

	case "textDocument/hover":
		var params struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position Position `json:"position"`
		}
		if err := json.Unmarshal(req.Params, &params); err == nil {
			hover := s.provideHover(params.TextDocument.URI, params.Position)
			s.sendResponse(req.ID, hover)
		} else {
			s.sendResponse(req.ID, nil)
		}

	case "textDocument/definition":
		var params struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position Position `json:"position"`
		}
		if err := json.Unmarshal(req.Params, &params); err == nil {
			loc := s.provideDefinition(params.TextDocument.URI, params.Position)
			s.sendResponse(req.ID, loc)
		} else {
			s.sendResponse(req.ID, nil)
		}

	default:
		if req.ID != nil {
			s.sendResponse(req.ID, nil)
		}
	}
}

func (s *Server) validateAndPublish(uri, text string) {
	rep := diagnostics.NewReporter(uri, text)
	lex := lexer.NewLexer(uri, text, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()
	s.astMap[uri] = prog

	if !rep.HasErrors() {
		analyzer := semantic.NewAnalyzer(rep)
		analyzer.Analyze(prog)
	}

	var diags []Diagnostic
	for _, diag := range rep.Diagnostics() {
		line := diag.Position.Line - 1
		if line < 0 {
			line = 0
		}
		col := diag.Position.Column - 1
		if col < 0 {
			col = 0
		}

		severity := 1 // Error
		if diag.Severity == diagnostics.SeverityWarning {
			severity = 2
		} else if diag.Severity == diagnostics.SeverityInfo {
			severity = 3
		}

		diags = append(diags, Diagnostic{
			Range: Range{
				Start: Position{Line: line, Character: col},
				End:   Position{Line: line, Character: col + 5},
			},
			Severity: severity,
			Source:   "garudaku",
			Message:  diag.Message,
		})
	}

	s.sendNotification("textDocument/publishDiagnostics", map[string]interface{}{
		"uri":         uri,
		"diagnostics": diags,
	})
}

func (s *Server) provideCompletions(uri string, pos Position) []CompletionItem {
	var items []CompletionItem

	text := s.docs[uri]
	lines := strings.Split(text, "\n")
	prefix := ""
	if pos.Line < len(lines) {
		lineText := lines[pos.Line]
		if pos.Character <= len(lineText) {
			prefix = lineText[:pos.Character]
		}
	}

	// Jika pengguna mengetik titik setelah nama modul pustaka (contoh: "matematika.", "teks.")
	for _, modName := range []string{"matematika", "teks", "berkas", "waktu", "sistem", "json", "jaringan", "daftar", "peta", "kripto", "templat", "basisdata", "terminal", "arsip", "ffi", "sql", "antarmuka"} {
		if strings.HasSuffix(prefix, modName+".") {
			mod := stdlib.GetModule(modName)
			if mod != nil {
				for memberName := range mod.Members {
					items = append(items, CompletionItem{
						Label:  memberName,
						Kind:   3, // Function
						Detail: fmt.Sprintf("%s.%s", modName, memberName),
					})
				}
			}
			return items
		}
	}

	// Kata Kunci Garudaku
	keywords := []struct {
		kw   string
		desc string
	}{
		{"tetapkan", "Deklarasi variabel baru (inferensi tipe atau eksplisit)"},
		{"konstan", "Deklarasi konstanta nilai tetap"},
		{"fungsi", "Mendefinisikan fungsi atau metode baru"},
		{"jika", "Percabangan kondisi logika"},
		{"atau_jika", "Percabangan alternatif bersyarat"},
		{"selain", "Percabangan alternatif penutup"},
		{"untuk", "Perulangan rentang atau koleksi"},
		{"selama", "Perulangan bersyarat (while loop)"},
		{"kembalikan", "Mengembalikan nilai dari pemanggilan fungsi"},
		{"berhenti", "Menghentikan perulangan saat ini (break)"},
		{"lanjutkan", "Melanjutkan iterasi perulangan berikutnya (continue)"},
		{"coba", "Blok penanganan eksepsi rawan galat"},
		{"tangkap", "Blok penerima galat yang dilempar"},
		{"akhirnya", "Blok penutup yang selalu dieksekusi"},
		{"lempar", "Melemparkan galat (exception) baru"},
		{"jalankan", "Menjalankan fungsi di latar belakang secara asinkron"},
		{"kelas", "Deklarasi cetak biru objek berorientasi objek (OOP)"},
		{"bangun", "Konstruktor inisialisasi instansiasi kelas"},
		{"gunakan", "Mengimpor modul pustaka standar"},
		{"tampilkan", "Mencetak teks atau nilai ke output terminal"},
		{"benar", "Literal logika Benar (True)"},
		{"salah", "Literal logika Salah (False)"},
		{"kosong", "Literal nilai kosong (Nil/Null)"},
	}

	for _, k := range keywords {
		items = append(items, CompletionItem{
			Label:         k.kw,
			Kind:          14, // Keyword
			Detail:        "Kata Kunci Garudaku",
			Documentation: k.desc,
		})
	}

	// Tipe Data Resmi
	types := []string{"Bilangan", "Desimal", "Teks", "Logika", "Karakter", "Daftar", "Peta", "Kosong", "Bebas"}
	for _, t := range types {
		items = append(items, CompletionItem{
			Label:  t,
			Kind:   7, // Class/Type
			Detail: "Tipe Data Bawaan Garudaku",
		})
	}

	// Modul Pustaka Standar
	modules := []string{"matematika", "teks", "berkas", "waktu", "sistem", "json", "jaringan", "daftar", "peta", "kripto", "templat", "basisdata", "terminal", "arsip", "ffi", "sql", "antarmuka"}
	for _, m := range modules {
		items = append(items, CompletionItem{
			Label:  m,
			Kind:   9, // Module
			Detail: "Pustaka Standar Garudaku",
		})
	}

	// Simbol dalam dokumen saat ini
	if prog, ok := s.astMap[uri]; ok && prog != nil {
		for _, stmt := range prog.Pernyataan {
			switch st := stmt.(type) {
			case *ast.FunctionDecl:
				items = append(items, CompletionItem{
					Label:  st.Name.Value,
					Kind:   3, // Function
					Detail: "Fungsi Lokal",
				})
			case *ast.ClassDecl:
				items = append(items, CompletionItem{
					Label:  st.Name.Value,
					Kind:   7, // Class
					Detail: "Kelas Lokal",
				})
			case *ast.VarDecl:
				items = append(items, CompletionItem{
					Label:  st.Name.Value,
					Kind:   6, // Variable
					Detail: "Variabel",
				})
			}
		}
	}

	return items
}

func (s *Server) provideHover(uri string, pos Position) *Hover {
	text := s.docs[uri]
	lines := strings.Split(text, "\n")
	if pos.Line >= len(lines) {
		return nil
	}

	line := lines[pos.Line]
	word := extractWordAt(line, pos.Character)
	if word == "" {
		return nil
	}

	// 1. Dokumentasi Modul Bawaan
	if docs, ok := stdlibDocs[word]; ok {
		return &Hover{
			Contents: HoverContents{
				Kind:  "markdown",
				Value: docs,
			},
		}
	}

	// 2. Simbol Lokal dalam AST
	if prog, ok := s.astMap[uri]; ok && prog != nil {
		for _, stmt := range prog.Pernyataan {
			switch st := stmt.(type) {
			case *ast.FunctionDecl:
				if st.Name.Value == word {
					sig := fmt.Sprintf("```garudaku\nfungsi %s(", st.Name.Value)
					var pList []string
					for _, p := range st.Parameters {
						t := "Bebas"
						if p.Type != nil {
							t = p.Type.String()
						}
						pList = append(pList, fmt.Sprintf("%s: %s", p.Name.Value, t))
					}
					sig += strings.Join(pList, ", ") + ")"
					if st.ReturnType != nil {
						sig += ": " + st.ReturnType.String()
					}
					sig += "\n```\nFungsi dideklarasikan pada baris " + strconv.Itoa(st.Posisi().Line)
					return &Hover{
						Contents: HoverContents{Kind: "markdown", Value: sig},
					}
				}
			case *ast.ClassDecl:
				if st.Name.Value == word {
					val := fmt.Sprintf("```garudaku\nkelas %s\n```\nKelas dideklarasikan pada baris %d.", st.Name.Value, st.Posisi().Line)
					return &Hover{
						Contents: HoverContents{Kind: "markdown", Value: val},
					}
				}
			}
		}
	}

	return nil
}

func (s *Server) provideDefinition(uri string, pos Position) interface{} {
	text := s.docs[uri]
	lines := strings.Split(text, "\n")
	if pos.Line >= len(lines) {
		return nil
	}

	word := extractWordAt(lines[pos.Line], pos.Character)
	if word == "" {
		return nil
	}

	if prog, ok := s.astMap[uri]; ok && prog != nil {
		for _, stmt := range prog.Pernyataan {
			switch st := stmt.(type) {
			case *ast.FunctionDecl:
				if st.Name.Value == word {
					l := st.Posisi().Line - 1
					c := st.Posisi().Column - 1
					return Location{
						URI: uri,
						Range: Range{
							Start: Position{Line: l, Character: c},
							End:   Position{Line: l, Character: c + len(word)},
						},
					}
				}
			case *ast.ClassDecl:
				if st.Name.Value == word {
					l := st.Posisi().Line - 1
					c := st.Posisi().Column - 1
					return Location{
						URI: uri,
						Range: Range{
							Start: Position{Line: l, Character: c},
							End:   Position{Line: l, Character: c + len(word)},
						},
					}
				}
			case *ast.VarDecl:
				if st.Name.Value == word {
					l := st.Posisi().Line - 1
					c := st.Posisi().Column - 1
					return Location{
						URI: uri,
						Range: Range{
							Start: Position{Line: l, Character: c},
							End:   Position{Line: l, Character: c + len(word)},
						},
					}
				}
			}
		}
	}

	return nil
}

func extractWordAt(line string, charIdx int) string {
	if charIdx > len(line) {
		charIdx = len(line)
	}

	start := charIdx
	for start > 0 && isWordChar(rune(line[start-1])) {
		start--
	}

	end := charIdx
	for end < len(line) && isWordChar(rune(line[end])) {
		end++
	}

	if start >= end {
		return ""
	}
	return line[start:end]
}

func isWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}

var stdlibDocs = map[string]string{
	"matematika": "### Modul `matematika`\nPustaka standar untuk komputasi matematis: `akar`, `pangkat`, `mutlak`, `bulat`, `maks`, `min`, `PI`, `E`.",
	"teks":       "### Modul `teks`\nPustaka manipulasi string UTF-8: `panjang`, `huruf_besar`, `huruf_kecil`, `potong`, `ganti`, `format`.",
	"berkas":     "### Modul `berkas`\nPustaka operasi I/O berkas: `baca`, `tulis`, `apakah_ada`, `hapus`.",
	"waktu":      "### Modul `waktu`\nPustaka pewaktu sistem: `sekarang`, `sekarang_mili`, `tanggal`, `tunggu`.",
	"sistem":     "### Modul `sistem`\nPustaka informasi OS: `nama_os`, `arsitektur`, `argumen`, `tanya`, `keluar`.",
	"json":       "### Modul `json`\nPustaka serialisasi JSON: `urai`, `susun`, `cantik`, `valid`.",
	"jaringan":   "### Modul `jaringan`\nPustaka HTTP Client & Server: `layani`, `layani_statis`, `ambil`, `kirim`, `status_kode`.",
	"daftar":     "### Modul `daftar`\nPustaka array dinamis: `panjang`, `tambah`, `ambil`, `sisip`, `hapus`, `petakan`, `saring`, `lipat`.",
	"peta":       "### Modul `peta`\nPustaka hash map: `ukuran`, `kunci`, `nilai`, `pasang`, `ambil`, `hapus`.",
	"kripto":     "### Modul `kripto`\nPustaka enkripsi & hashing: `sha256`, `sha512`, `md5`, `base64_enkode`, `uuid`, `acak_teks`.",
	"templat":    "### Modul `templat`\nPustaka template engine HTML: `render`, `render_berkas`.",
	"basisdata":  "### Modul `basisdata`\nPustaka basis data dokumen JSON tertanam: `buka`, `simpan`, `ambil`, `semua`, `hapus`, `tutup`.",
	"terminal":   "### Modul `terminal`\nPustaka pewarnaan konsol ANSI: `warna`, `cetak_warna`, `tebal`, `bersihkan`.",
	"arsip":      "### Modul `arsip`\nPustaka kompresi zip mandiri: `kompres_zip`, `ekstrak_zip`.",
	"ffi":        "### Modul `ffi`\nPustaka Foreign Function Interface (FFI): `muat`, `panggil`, `bebas`, `kotak_pesan`, `suara_bip`, `pid`, `memori`.",
	"sql":        "### Modul `sql`\nPustaka basis data relasional SQL tertanam: `buka`, `eksekusi`, `kueri`, `tabel_daftar`, `tutup`.",
	"antarmuka":  "### Modul `antarmuka`\nPustaka antarmuka grafis desktop (GUI): `buat_jendela`, `pesan`, `konfirmasi`.",
	"tampilkan":  "```garudaku\ntampilkan(nilai...)\n```\nMencetak nilai teks atau ekspresi ke output konsol standar.",
}
