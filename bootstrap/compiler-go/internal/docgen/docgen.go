package docgen

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

// DocItem merepresentasikan entri dokumentasi sebuah simbol (fungsi, kelas, konstanta).
type DocItem struct {
	Name        string
	Kind        string // "Fungsi", "Kelas", "Konstanta"
	Signature   string
	Description string
	Params      []DocParam
	ReturnType  string
	Methods     []DocItem
}

// DocParam merepresentasikan parameter fungsi/metode.
type DocParam struct {
	Name        string
	Type        string
	Description string
}

// DocFile merepresentasikan satu berkas yang didokumentasikan.
type DocFile struct {
	Filename    string
	Description string
	Items       []DocItem
}

// Generator mengekstraksi dan menyusun dokumentasi dari kode sumber Garudaku.
type Generator struct {
	Files []DocFile
}

// NewGenerator membuat instance baru generator dokumentasi.
func NewGenerator() *Generator {
	return &Generator{Files: []DocFile{}}
}

// ExtractFile mengekstrak informasi dokumentasi dari sebuah berkas .gku.
func (g *Generator) ExtractFile(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	src := string(content)

	rep := diagnostics.NewReporter(filePath, src)
	lex := lexer.NewLexer(filePath, src, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()

	lines := strings.Split(src, "\n")
	fileDoc := DocFile{
		Filename: filepath.Base(filePath),
		Items:    []DocItem{},
	}

	// Ekstrak deskripsi berkas dari komentar baris awal
	var headerComments []string
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "//") {
			comment := strings.TrimSpace(strings.TrimPrefix(trimmed, "//"))
			headerComments = append(headerComments, comment)
		} else if trimmed == "" {
			continue
		} else {
			break
		}
	}
	if len(headerComments) > 0 {
		fileDoc.Description = strings.Join(headerComments, " ")
	}

	for _, stmt := range prog.Pernyataan {
		switch s := stmt.(type) {
		case *ast.FunctionDecl:
			desc := extractCommentsBeforeLine(lines, s.Posisi().Line-1)
			var params []DocParam
			for _, p := range s.Parameters {
				pType := "Bebas"
				if p.Type != nil {
					pType = p.Type.String()
				}
				params = append(params, DocParam{
					Name: p.Name.Value,
					Type: pType,
				})
			}
			retType := "Kosong"
			if s.ReturnType != nil {
				retType = s.ReturnType.String()
			}

			sig := fmt.Sprintf("fungsi %s(", s.Name.Value)
			var paramStrs []string
			for _, p := range params {
				paramStrs = append(paramStrs, fmt.Sprintf("%s: %s", p.Name, p.Type))
			}
			sig += strings.Join(paramStrs, ", ") + ")"
			if retType != "Kosong" {
				sig += ": " + retType
			}

			fileDoc.Items = append(fileDoc.Items, DocItem{
				Name:        s.Name.Value,
				Kind:        "Fungsi",
				Signature:   sig,
				Description: desc,
				Params:      params,
				ReturnType:  retType,
			})

		case *ast.ClassDecl:
			desc := extractCommentsBeforeLine(lines, s.Posisi().Line-1)
			classItem := DocItem{
				Name:        s.Name.Value,
				Kind:        "Kelas",
				Signature:   "kelas " + s.Name.Value,
				Description: desc,
				Methods:     []DocItem{},
			}
			for _, m := range s.Methods {
				mDesc := extractCommentsBeforeLine(lines, m.Posisi().Line-1)
				var mParams []DocParam
				for _, p := range m.Parameters {
					pType := "Bebas"
					if p.Type != nil {
						pType = p.Type.String()
					}
					mParams = append(mParams, DocParam{
						Name: p.Name.Value,
						Type: pType,
					})
				}
				mRet := "Kosong"
				if m.ReturnType != nil {
					mRet = m.ReturnType.String()
				}
				mSig := fmt.Sprintf("fungsi %s(", m.Name.Value)
				var paramStrs []string
				for _, p := range mParams {
					paramStrs = append(paramStrs, fmt.Sprintf("%s: %s", p.Name, p.Type))
				}
				mSig += strings.Join(paramStrs, ", ") + ")"
				if mRet != "Kosong" {
					mSig += ": " + mRet
				}

				classItem.Methods = append(classItem.Methods, DocItem{
					Name:        m.Name.Value,
					Kind:        "Metode",
					Signature:   mSig,
					Description: mDesc,
					Params:      mParams,
					ReturnType:  mRet,
				})
			}
			fileDoc.Items = append(fileDoc.Items, classItem)

		case *ast.ConstDecl:
			desc := extractCommentsBeforeLine(lines, s.Posisi().Line-1)
			cType := "Bebas"
			if s.Type != nil {
				cType = s.Type.String()
			}
			fileDoc.Items = append(fileDoc.Items, DocItem{
				Name:        s.Name.Value,
				Kind:        "Konstanta",
				Signature:   fmt.Sprintf("konstan %s: %s", s.Name.Value, cType),
				Description: desc,
			})
		}
	}

	g.Files = append(g.Files, fileDoc)
	return nil
}

// GenerateHTML menghasilkan dokumen HTML dokumentasi mandiri.
func (g *Generator) GenerateHTML(title string) string {
	if title == "" {
		title = "Dokumentasi Garudaku"
	}

	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n<html lang=\"id\">\n<head>\n")
	sb.WriteString("<meta charset=\"utf-8\">\n")
	sb.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	sb.WriteString(fmt.Sprintf("<title>%s</title>\n", html.EscapeString(title)))
	sb.WriteString("<style>\n")
	sb.WriteString(`
:root {
  --bg-primary: #0f172a;
  --bg-secondary: #1e293b;
  --bg-card: #1e293b;
  --text-main: #f8fafc;
  --text-muted: #94a3b8;
  --accent: #38bdf8;
  --border: #334155;
  --code-bg: #0b1120;
  --tag-bg: #0369a1;
}
* { box-sizing: border-box; margin: 0; padding: 0; }
body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
  background-color: var(--bg-primary);
  color: var(--text-main);
  line-height: 1.6;
  display: flex;
  min-height: 100vh;
}
.sidebar {
  width: 280px;
  background: var(--bg-secondary);
  border-right: 1px solid var(--border);
  padding: 24px;
  position: sticky;
  top: 0;
  height: 100vh;
  overflow-y: auto;
}
.sidebar h2 { font-size: 1.1rem; color: var(--accent); margin-bottom: 12px; }
.sidebar ul { list-style: none; margin-bottom: 24px; }
.sidebar li { margin-bottom: 8px; }
.sidebar a { color: var(--text-muted); text-decoration: none; font-size: 0.9rem; transition: color 0.2s; }
.sidebar a:hover { color: var(--accent); }
.content {
  flex: 1;
  padding: 40px 48px;
  max-width: 960px;
}
.header { margin-bottom: 40px; border-bottom: 1px solid var(--border); padding-bottom: 24px; }
.header h1 { font-size: 2rem; color: var(--text-main); margin-bottom: 8px; }
.header p { color: var(--text-muted); font-size: 1.05rem; }
.file-section { margin-bottom: 48px; }
.file-title { font-size: 1.4rem; color: var(--accent); margin-bottom: 16px; border-bottom: 1px dashed var(--border); padding-bottom: 8px; }
.item-card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 20px;
  margin-bottom: 20px;
}
.item-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }
.item-name { font-size: 1.15rem; font-weight: 600; color: #fff; }
.item-tag {
  font-size: 0.75rem;
  background: var(--tag-bg);
  color: #fff;
  padding: 3px 8px;
  border-radius: 4px;
  text-transform: uppercase;
  font-weight: 700;
}
.sig-box {
  background: var(--code-bg);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 10px 14px;
  font-family: "JetBrains Mono", Consolas, Monaco, monospace;
  font-size: 0.88rem;
  color: #e2e8f0;
  margin-bottom: 12px;
  overflow-x: auto;
}
.item-desc { color: var(--text-muted); font-size: 0.92rem; margin-bottom: 12px; }
.method-box {
  margin-top: 16px;
  padding-left: 16px;
  border-left: 2px solid var(--border);
}
.param-table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 8px;
  font-size: 0.88rem;
}
.param-table th, .param-table td {
  text-align: left;
  padding: 6px 10px;
  border-bottom: 1px solid var(--border);
}
.param-table th { color: var(--text-muted); font-weight: 600; }
`)
	sb.WriteString("</style>\n</head>\n<body>\n")

	// Sidebar
	sb.WriteString("<nav class=\"sidebar\">\n")
	sb.WriteString("<h2>Daftar Berkas</h2>\n<ul>\n")
	for _, f := range g.Files {
		safeID := sanitizeID(f.Filename)
		sb.WriteString(fmt.Sprintf("<li><a href=\"#%s\">%s</a></li>\n", safeID, html.EscapeString(f.Filename)))
	}
	sb.WriteString("</ul>\n")
	sb.WriteString("<h2>Daftar Simbol</h2>\n<ul>\n")
	for _, f := range g.Files {
		for _, it := range f.Items {
			safeID := sanitizeID(f.Filename + "_" + it.Name)
			sb.WriteString(fmt.Sprintf("<li><a href=\"#%s\">%s</a></li>\n", safeID, html.EscapeString(it.Name)))
		}
	}
	sb.WriteString("</ul>\n</nav>\n")

	// Main Content
	sb.WriteString("<main class=\"content\">\n")
	sb.WriteString("<div class=\"header\">\n")
	sb.WriteString(fmt.Sprintf("<h1>%s</h1>\n", html.EscapeString(title)))
	sb.WriteString("<p>Dokumentasi Resmi Kode Sumber Garudaku (.gku)</p>\n")
	sb.WriteString("</div>\n")

	for _, f := range g.Files {
		safeFileID := sanitizeID(f.Filename)
		sb.WriteString(fmt.Sprintf("<section class=\"file-section\" id=\"%s\">\n", safeFileID))
		sb.WriteString(fmt.Sprintf("<h2 class=\"file-title\">Berkas: %s</h2>\n", html.EscapeString(f.Filename)))
		if f.Description != "" {
			sb.WriteString(fmt.Sprintf("<p class=\"item-desc\">%s</p>\n", html.EscapeString(f.Description)))
		}

		for _, it := range f.Items {
			safeItemID := sanitizeID(f.Filename + "_" + it.Name)
			sb.WriteString(fmt.Sprintf("<div class=\"item-card\" id=\"%s\">\n", safeItemID))
			sb.WriteString("<div class=\"item-header\">\n")
			sb.WriteString(fmt.Sprintf("<span class=\"item-name\">%s</span>\n", html.EscapeString(it.Name)))
			sb.WriteString(fmt.Sprintf("<span class=\"item-tag\">%s</span>\n", html.EscapeString(it.Kind)))
			sb.WriteString("</div>\n")

			sb.WriteString(fmt.Sprintf("<div class=\"sig-box\">%s</div>\n", html.EscapeString(it.Signature)))

			if it.Description != "" {
				sb.WriteString(fmt.Sprintf("<div class=\"item-desc\">%s</div>\n", html.EscapeString(it.Description)))
			}

			if len(it.Params) > 0 {
				sb.WriteString("<table class=\"param-table\">\n")
				sb.WriteString("<thead><tr><th>Parameter</th><th>Tipe Data</th></tr></thead>\n<tbody>\n")
				for _, p := range it.Params {
					sb.WriteString(fmt.Sprintf("<tr><td><code>%s</code></td><td><code>%s</code></td></tr>\n",
						html.EscapeString(p.Name), html.EscapeString(p.Type)))
				}
				sb.WriteString("</tbody></table>\n")
			}

			if len(it.Methods) > 0 {
				sb.WriteString("<div class=\"method-box\">\n")
				sb.WriteString("<h4 style=\"margin-bottom:8px; color:var(--text-muted);\">Metode Kelas:</h4>\n")
				for _, m := range it.Methods {
					sb.WriteString(fmt.Sprintf("<div class=\"sig-box\">%s</div>\n", html.EscapeString(m.Signature)))
					if m.Description != "" {
						sb.WriteString(fmt.Sprintf("<div class=\"item-desc\">%s</div>\n", html.EscapeString(m.Description)))
					}
				}
				sb.WriteString("</div>\n")
			}

			sb.WriteString("</div>\n")
		}

		sb.WriteString("</section>\n")
	}

	sb.WriteString("</main>\n</body>\n</html>\n")
	return sb.String()
}

func extractCommentsBeforeLine(lines []string, targetLine0 int) string {
	var comments []string
	curr := targetLine0 - 1
	for curr >= 0 {
		line := strings.TrimSpace(lines[curr])
		if strings.HasPrefix(line, "///") {
			comments = append([]string{strings.TrimSpace(strings.TrimPrefix(line, "///"))}, comments...)
			curr--
		} else if strings.HasPrefix(line, "//") {
			comments = append([]string{strings.TrimSpace(strings.TrimPrefix(line, "//"))}, comments...)
			curr--
		} else {
			break
		}
	}
	return strings.Join(comments, " ")
}

func sanitizeID(s string) string {
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "\\", "_")
	return strings.ToLower(s)
}
