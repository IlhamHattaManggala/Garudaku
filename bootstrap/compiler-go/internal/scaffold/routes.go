package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

// RouteEntry merepresentasikan satu endpoint rute yang terdaftar dalam aplikasi.
type RouteEntry struct {
	Method   string
	Path     string
	Location string
}

// InspectRoutes memindai berkas sumber Garudaku dan mengekstrak seluruh rute Nusantara.
func InspectRoutes(targetPath string) ([]RouteEntry, error) {
	filesToScan := []string{}

	if targetPath != "" {
		if fi, err := os.Stat(targetPath); err == nil && !fi.IsDir() {
			filesToScan = append(filesToScan, targetPath)
		} else if err == nil && fi.IsDir() {
			_ = filepath.Walk(targetPath, func(path string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() && strings.HasSuffix(path, ".gku") && !strings.HasSuffix(path, ".nusa.gku") {
					filesToScan = append(filesToScan, path)
				}
				return nil
			})
		}
	} else {
		// Pindai utama.gku, rute/, dan sumber/
		for _, c := range []string{filepath.Join("sumber", "utama.gku"), "utama.gku"} {
			if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
				filesToScan = append(filesToScan, c)
			}
		}
		for _, dir := range []string{"rute", "sumber"} {
			if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
				_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
					if err == nil && !info.IsDir() && strings.HasSuffix(path, ".gku") && !strings.HasSuffix(path, ".nusa.gku") {
						filesToScan = append(filesToScan, path)
					}
					return nil
				})
			}
		}
	}

	if len(filesToScan) == 0 {
		return nil, fmt.Errorf("tidak ditemukan berkas sumber Garudaku untuk diinspeksi")
	}

	var allRoutes []RouteEntry
	for _, f := range filesToScan {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		routes := parseRoutesFromFile(f, string(data))
		allRoutes = append(allRoutes, routes...)
	}

	return allRoutes, nil
}

func parseRoutesFromFile(filePath, source string) []RouteEntry {
	rep := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()

	var routes []RouteEntry

	var walkStmt func(stmt ast.Statement)
	var walkExpr func(expr ast.Expression)

	walkExpr = func(expr ast.Expression) {
		if expr == nil {
			return
		}
		if call, ok := expr.(*ast.CallExpr); ok {
			if member, isMember := call.Function.(*ast.MemberExpr); isMember {
				prop := strings.ToLower(member.Property)
				method := ""
				routePath := ""

				switch prop {
				case "dapatkan":
					method = "GET"
					if len(call.Arguments) >= 1 {
						if str, ok := call.Arguments[0].(*ast.StringLiteral); ok {
							routePath = str.Value
						}
					}
				case "kirim", "pos":
					method = "POST"
					if len(call.Arguments) >= 1 {
						if str, ok := call.Arguments[0].(*ast.StringLiteral); ok {
							routePath = str.Value
						}
					}
				case "ubah", "taruh":
					method = "PUT"
					if len(call.Arguments) >= 1 {
						if str, ok := call.Arguments[0].(*ast.StringLiteral); ok {
							routePath = str.Value
						}
					}
				case "hapus":
					method = "DELETE"
					if len(call.Arguments) >= 1 {
						if str, ok := call.Arguments[0].(*ast.StringLiteral); ok {
							routePath = str.Value
						}
					}
				case "sumber", "resource":
					if len(call.Arguments) >= 1 {
						if str, ok := call.Arguments[0].(*ast.StringLiteral); ok {
							base := str.Value
							loc := fmt.Sprintf("%s:%d", filePath, call.Posisi().Line)
							routes = append(routes,
								RouteEntry{Method: "GET", Path: base, Location: loc},
								RouteEntry{Method: "GET", Path: base + "/tambah", Location: loc},
								RouteEntry{Method: "POST", Path: base, Location: loc},
								RouteEntry{Method: "GET", Path: base + "/:id", Location: loc},
								RouteEntry{Method: "GET", Path: base + "/:id/ubah", Location: loc},
								RouteEntry{Method: "PUT", Path: base + "/:id", Location: loc},
								RouteEntry{Method: "DELETE", Path: base + "/:id", Location: loc},
							)
						}
					}
				case "daftarkan_rute":
					if len(call.Arguments) >= 2 {
						if mStr, ok := call.Arguments[0].(*ast.StringLiteral); ok {
							method = strings.ToUpper(mStr.Value)
						}
						if pStr, ok := call.Arguments[1].(*ast.StringLiteral); ok {
							routePath = pStr.Value
						}
					}
				}

				if method != "" && routePath != "" {
					loc := fmt.Sprintf("%s:%d", filePath, call.Posisi().Line)
					routes = append(routes, RouteEntry{
						Method:   method,
						Path:     routePath,
						Location: loc,
					})
				}
			}

			// Telusuri argumen
			for _, arg := range call.Arguments {
				walkExpr(arg)
			}
		}
	}

	walkStmt = func(stmt ast.Statement) {
		if stmt == nil {
			return
		}
		switch s := stmt.(type) {
		case *ast.ExprStmt:
			walkExpr(s.Expression)
		case *ast.BlockStmt:
			for _, st := range s.Statements {
				walkStmt(st)
			}
		case *ast.IfStmt:
			walkStmt(s.Consequence)
			for _, alt := range s.ElseIfs {
				walkStmt(alt.Conseq)
			}
			if s.Alternative != nil {
				walkStmt(s.Alternative)
			}
		case *ast.FunctionDecl:
			if s.Body != nil {
				walkStmt(s.Body)
			}
		case *ast.ClassDecl:
			for _, m := range s.Methods {
				walkStmt(m)
			}
		}
	}

	for _, stmt := range prog.Pernyataan {
		walkStmt(stmt)
	}

	return routes
}

// PrintRoutesTable menampilkan tabel daftar rute yang rapi di terminal.
func PrintRoutesTable(routes []RouteEntry) {
	fmt.Println("================================================================================")
	fmt.Println("GARUDAKU INSPEKSI RUTE APLIKASI (FRAMEWORK NUSANTARA)")
	fmt.Println("================================================================================")

	if len(routes) == 0 {
		fmt.Println("Tidak ada rute Nusantara yang terdeteksi.")
		return
	}

	maxMethodLen := 6
	maxPathLen := 20
	maxLocLen := 25

	for _, r := range routes {
		if len(r.Method) > maxMethodLen {
			maxMethodLen = len(r.Method)
		}
		if len(r.Path) > maxPathLen {
			maxPathLen = len(r.Path)
		}
		if len(r.Location) > maxLocLen {
			maxLocLen = len(r.Location)
		}
	}

	lineSep := fmt.Sprintf("+-%s-+-%s-+-%s-+",
		strings.Repeat("-", maxMethodLen),
		strings.Repeat("-", maxPathLen),
		strings.Repeat("-", maxLocLen),
	)

	fmt.Println(lineSep)
	fmt.Printf("| %-*s | %-*s | %-*s |\n",
		maxMethodLen, "METODE",
		maxPathLen, "POLA RUTE",
		maxLocLen, "LOKASI DEFINISI",
	)
	fmt.Println(lineSep)

	for _, r := range routes {
		fmt.Printf("| %-*s | %-*s | %-*s |\n",
			maxMethodLen, r.Method,
			maxPathLen, r.Path,
			maxLocLen, r.Location,
		)
	}
	fmt.Println(lineSep)
	fmt.Printf("Total: %d rute terdaftar.\n", len(routes))
}
