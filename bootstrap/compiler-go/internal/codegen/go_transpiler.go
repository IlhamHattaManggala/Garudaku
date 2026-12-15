package codegen

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/stdlib"
)

type gkuType int

const (
	tyAny gkuType = iota
	tyInt
	tyFloat
	tyString
	tyBool
	tyVoid
)

type importedModule struct {
	name    string
	program *ast.Program
}

// GoTranspiler mengompilasi AST Garudaku (termasuk kelas, modul, closure, dan stdlib) menjadi kode sumber Go native.
type GoTranspiler struct {
	sb         strings.Builder
	indent     int
	scopes     []map[string]gkuType
	funcReturn map[string]gkuType
	funcParams map[string][]gkuType
	funcSet    map[string]bool
	classSet   map[string]bool
	stdlibMods map[string]bool
	modRename  map[string]map[string]string
	currentMod string
	tempSeq    int
	inClass    bool
	baseDir    string
}

// NewGoTranspiler membuat instance transpiler AST -> Go.
func NewGoTranspiler() *GoTranspiler {
	return &GoTranspiler{
		scopes:     []map[string]gkuType{make(map[string]gkuType)},
		funcReturn: make(map[string]gkuType),
		funcParams: make(map[string][]gkuType),
		funcSet:    make(map[string]bool),
		classSet:   make(map[string]bool),
		stdlibMods: make(map[string]bool),
		modRename:  make(map[string]map[string]string),
	}
}

func (gt *GoTranspiler) pushScope() {
	gt.scopes = append(gt.scopes, make(map[string]gkuType))
}

func (gt *GoTranspiler) popScope() {
	if len(gt.scopes) > 1 {
		gt.scopes = gt.scopes[:len(gt.scopes)-1]
	}
}

func (gt *GoTranspiler) setVar(name string, t gkuType) {
	gt.scopes[len(gt.scopes)-1][name] = t
}

func (gt *GoTranspiler) getVar(name string) (gkuType, bool) {
	for i := len(gt.scopes) - 1; i >= 0; i-- {
		if t, ok := gt.scopes[i][name]; ok {
			return t, true
		}
	}
	return tyAny, false
}

func (gt *GoTranspiler) line(s string) {
	gt.sb.WriteString(strings.Repeat("\t", gt.indent))
	gt.sb.WriteString(s)
	gt.sb.WriteByte('\n')
}

func mapAnnotation(ta *ast.TypeAnnotation) gkuType {
	if ta == nil {
		return tyAny
	}
	switch strings.ToLower(ta.Name) {
	case "bilangan", "int", "integer":
		return tyInt
	case "desimal", "float", "pecahan":
		return tyFloat
	case "teks", "string":
		return tyString
	case "logika", "bool", "boolean":
		return tyBool
	case "kosong", "void":
		return tyVoid
	default:
		return tyAny
	}
}

func goTypeName(t gkuType) string {
	switch t {
	case tyInt:
		return "int64"
	case tyFloat:
		return "float64"
	case tyString:
		return "string"
	case tyBool:
		return "bool"
	default:
		return "any"
	}
}

var goKeywords = map[string]bool{
	"break": true, "default": true, "func": true, "interface": true, "select": true,
	"case": true, "defer": true, "go": true, "map": true, "struct": true,
	"chan": true, "else": true, "goto": true, "package": true, "switch": true,
	"const": true, "fallthrough": true, "if": true, "range": true, "type": true,
	"continue": true, "for": true, "import": true, "return": true, "var": true,
	"main": true, "init": true, "any": true, "error": true, "string": true,
}

func safeIdent(name string) string {
	if goKeywords[name] {
		return "_g_" + name
	}
	return name
}

func blockHasValueReturn(b *ast.BlockStmt) bool {
	if b == nil {
		return false
	}
	for _, st := range b.Statements {
		switch s := st.(type) {
		case *ast.ReturnStmt:
			if s.Value != nil {
				return true
			}
		case *ast.IfStmt:
			if blockHasValueReturn(s.Consequence) || blockHasValueReturn(s.Alternative) {
				return true
			}
			for _, ei := range s.ElseIfs {
				if blockHasValueReturn(ei.Conseq) {
					return true
				}
			}
		case *ast.WhileStmt:
			if blockHasValueReturn(s.Body) {
				return true
			}
		case *ast.ForStmt:
			if blockHasValueReturn(s.Body) {
				return true
			}
		case *ast.TryCatchStmt:
			if blockHasValueReturn(s.TryBlock) || blockHasValueReturn(s.CatchBlock) || blockHasValueReturn(s.FinallyBlock) {
				return true
			}
		}
	}
	return false
}

func resolveModuleForGo(name, baseDir string) string {
	candidates := []string{}
	addBase := func(dir string) {
		if dir == "" {
			return
		}
		candidates = append(candidates,
			filepath.Join(dir, name+".gku"),
			filepath.Join(dir, "rute", name+".gku"),
			filepath.Join(dir, "model", name+".gku"),
			filepath.Join(dir, "kendali", name+".gku"),
			filepath.Join(dir, "layanan", name+".gku"),
			filepath.Join(dir, "gerbang", name+".gku"),
			filepath.Join(dir, "sumber", name+".gku"),
			filepath.Join(dir, "sumber", "rute", name+".gku"),
			filepath.Join(dir, "pustaka", name+".gku"),
			filepath.Join(dir, "..", "pustaka", name+".gku"),
			filepath.Join(dir, "..", "Garudaku-Language", "pustaka", name+".gku"),
		)
	}
	addBase(baseDir)
	addBase(".")
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		addBase(exeDir)
		addBase(filepath.Join(exeDir, ".."))
	}
	if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
		candidates = append(candidates, filepath.Join(localApp, "Garudaku", "pustaka", name+".gku"))
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return ""
}

func (gt *GoTranspiler) collectImports(prog *ast.Program, baseDir string, visited map[string]bool, ordered *[]importedModule) error {
	for _, st := range prog.Pernyataan {
		imp, ok := st.(*ast.ImportDecl)
		if !ok {
			continue
		}
		modName := imp.Module.Value
		if stdlib.GetModule(modName) != nil {
			gt.stdlibMods[modName] = true
			continue
		}
		modPath := resolveModuleForGo(modName, baseDir)
		if modPath == "" {
			continue
		}
		absPath, err := filepath.Abs(modPath)
		if err != nil {
			absPath = modPath
		}
		if visited[absPath] {
			continue
		}
		visited[absPath] = true
		data, err := os.ReadFile(absPath)
		if err != nil {
			return fmt.Errorf("gagal membaca modul impor '%s': %w", absPath, err)
		}
		rep := diagnostics.NewReporter(absPath, string(data))
		lex := lexer.NewLexer(absPath, string(data), rep)
		p := parser.NewParser(lex, rep)
		modProg := p.ParseProgram()
		if rep.HasErrors() {
			return fmt.Errorf("kesalahan sintaks pada modul '%s':\n%s", absPath, rep.FormatAll())
		}
		if err := gt.collectImports(modProg, filepath.Dir(absPath), visited, ordered); err != nil {
			return err
		}
		*ordered = append(*ordered, importedModule{name: modName, program: modProg})
	}
	return nil
}

// Transpile mengonversi AST Program Garudaku menjadi kode sumber Go lengkap.
func (gt *GoTranspiler) Transpile(program *ast.Program) (string, error) {
	visited := make(map[string]bool)
	var modules []importedModule
	if err := gt.collectImports(program, gt.baseDir, visited, &modules); err != nil {
		return "", err
	}

	type modFunc struct {
		modName string
		goName  string
		decl    *ast.FunctionDecl
	}
	var funcs []modFunc
	var classes []*ast.ClassDecl
	var mainStmts []ast.Statement
	var topVars []string
	topVarSet := make(map[string]bool)
	modExports := make(map[string][]string)

	registerProgram := func(prog *ast.Program, modName string) {
		if modName != "" && gt.modRename[modName] == nil {
			gt.modRename[modName] = make(map[string]string)
		}
		for _, stmt := range prog.Pernyataan {
			switch s := stmt.(type) {
			case *ast.ImportDecl:
				// Sudah diproses di collectImports
			case *ast.FunctionDecl:
				rt := mapAnnotation(s.ReturnType)
				if s.ReturnType == nil && blockHasValueReturn(s.Body) {
					rt = tyAny
				}
				goName := s.Name.Value
				if gt.funcSet[goName] {
					if modName != "" {
						goName = "_mod_" + modName + "_" + s.Name.Value
					} else {
						goName = "_main_" + s.Name.Value
					}
				}
				if modName != "" {
					gt.modRename[modName][s.Name.Value] = goName
				}
				if !gt.funcSet[goName] {
					gt.funcReturn[goName] = rt
					var pts []gkuType
					for _, fp := range s.Parameters {
						pts = append(pts, mapAnnotation(fp.Type))
					}
					gt.funcParams[goName] = pts
					gt.funcSet[goName] = true
					funcs = append(funcs, modFunc{modName: modName, goName: goName, decl: s})
				}
				if modName != "" {
					modExports[modName] = append(modExports[modName], s.Name.Value)
				}
			case *ast.ClassDecl:
				if !gt.classSet[s.Name.Value] {
					gt.classSet[s.Name.Value] = true
					gt.funcReturn[s.Name.Value] = tyAny
					classes = append(classes, s)
				}
				if modName != "" {
					modExports[modName] = append(modExports[modName], s.Name.Value)
				}
			case *ast.VarDecl:
				t := mapAnnotation(s.Type)
				if s.Type == nil && s.Value != nil {
					t = gt.inferExprType(s.Value)
				}
				if modName != "" {
					// Variabel top-level modul bisa dipanggil di lintas fungsi; gunakan any jika belum terdeklarasi
					t = tyAny
				}
				gt.setVar(s.Name.Value, t)
				if !topVarSet[s.Name.Value] {
					topVarSet[s.Name.Value] = true
					topVars = append(topVars, fmt.Sprintf("var %s %s", safeIdent(s.Name.Value), goTypeName(t)))
				}
				mainStmts = append(mainStmts, s)
				if modName != "" {
					modExports[modName] = append(modExports[modName], s.Name.Value)
				}
			case *ast.ConstDecl:
				t := mapAnnotation(s.Type)
				if s.Type == nil && s.Value != nil {
					t = gt.inferExprType(s.Value)
				}
				gt.setVar(s.Name.Value, t)
				if !topVarSet[s.Name.Value] {
					topVarSet[s.Name.Value] = true
					topVars = append(topVars, fmt.Sprintf("var %s %s", safeIdent(s.Name.Value), goTypeName(t)))
				}
				mainStmts = append(mainStmts, s)
				if modName != "" {
					modExports[modName] = append(modExports[modName], s.Name.Value)
				}
			default:
				mainStmts = append(mainStmts, stmt)
			}
		}
	}

	// Daftarkan modul stdlib sebagai variabel global
	for modName := range gt.stdlibMods {
		if !topVarSet[modName] {
			topVarSet[modName] = true
			gt.setVar(modName, tyAny)
			topVars = append(topVars, fmt.Sprintf("var %s map[string]any", safeIdent(modName)))
		}
	}

	// Daftarkan modul .gku impor
	for _, m := range modules {
		registerProgram(m.program, m.name)
		if !topVarSet[m.name] {
			topVarSet[m.name] = true
			gt.setVar(m.name, tyAny)
			topVars = append(topVars, fmt.Sprintf("var %s map[string]any", safeIdent(m.name)))
		}
	}

	// Daftarkan program utama
	registerProgram(program, "")

	// Emisi kelas
	for _, cls := range classes {
		if err := gt.emitClass(cls); err != nil {
			return "", err
		}
		gt.sb.WriteByte('\n')
	}

	// Emisi fungsi
	for _, mf := range funcs {
		gt.currentMod = mf.modName
		if err := gt.emitFunction(mf.decl, mf.goName); err != nil {
			return "", err
		}
		gt.sb.WriteByte('\n')
	}
	gt.currentMod = ""

	// Emisi func main()
	gt.line("func main() {")
	gt.indent++
	for modName := range gt.stdlibMods {
		gt.line(fmt.Sprintf("%s = _gLoadStdlib(%q)", safeIdent(modName), modName))
		gt.line(fmt.Sprintf("_ = %s", safeIdent(modName)))
	}
	for _, m := range modules {
		exports := modExports[m.name]
		gt.line(fmt.Sprintf("%s = map[string]any{", safeIdent(m.name)))
		gt.indent++
		seenExp := make(map[string]bool)
		for _, ex := range exports {
			if seenExp[ex] {
				continue
			}
			seenExp[ex] = true
			if gt.funcSet[ex] || gt.classSet[ex] {
				targetGo := ex
				if rn, ok := gt.modRename[m.name][ex]; ok {
					targetGo = rn
				}
				gt.line(fmt.Sprintf("%q: _gWrapCallable(%s),", ex, safeIdent(targetGo)))
			}
		}
		gt.indent--
		gt.line("}")
		gt.line(fmt.Sprintf("_ = %s", safeIdent(m.name)))
	}
	for _, st := range mainStmts {
		if err := gt.emitTopLevelInitOrStmt(st); err != nil {
			return "", err
		}
	}
	gt.indent--
	gt.line("}")

	bodyCode := gt.sb.String()

	var out strings.Builder
	out.WriteString("package main\n\n")
	out.WriteString("import (\n")
	out.WriteString("\t\"fmt\"\n")
	out.WriteString("\t\"reflect\"\n")
	out.WriteString("\t\"strconv\"\n")
	if len(gt.stdlibMods) > 0 {
		out.WriteString("\t\"garudaku/bootstrap/pkg/stdlib\"\n")
	}
	out.WriteString(")\n\n")
	for _, tv := range topVars {
		out.WriteString(tv + "\n")
	}
	if len(topVars) > 0 {
		out.WriteByte('\n')
	}
	out.WriteString(bodyCode)
	out.WriteByte('\n')
	out.WriteString(goRuntimeHelpers)
	if len(gt.stdlibMods) > 0 {
		out.WriteString(goStdlibBridge)
	}
	return out.String(), nil
}

func (gt *GoTranspiler) emitClass(cls *ast.ClassDecl) error {
	cName := safeIdent(cls.Name.Value)
	gt.line(fmt.Sprintf("func %s(_args ...any) any {", cName))
	gt.indent++
	gt.line(fmt.Sprintf("_self := &_gObj{Class: %q, Fields: make(map[string]any), Methods: make(map[string]func(...any) any)}", cls.Name.Value))
	gt.line("ini := _self")
	gt.line("_ = ini")

	gt.pushScope()
	gt.setVar("ini", tyAny)
	prevInClass := gt.inClass
	gt.inClass = true

	// Inisialisasi field bawaan
	for _, f := range cls.Fields {
		valCode := "nil"
		if f.Value != nil {
			vc, _, err := gt.emitExpr(f.Value)
			if err != nil {
				gt.inClass = prevInClass
				gt.popScope()
				return err
			}
			valCode = vc
		}
		gt.line(fmt.Sprintf("_self.Fields[%q] = %s", f.Name.Value, valCode))
	}

	// Daftarkan metode kelas
	for _, m := range cls.Methods {
		gt.line(fmt.Sprintf("_self.Methods[%q] = func(_margs ...any) any {", m.Name.Value))
		gt.pushScope()
		gt.indent++
		for idx, p := range m.Parameters {
			pName := safeIdent(p.Name.Value)
			gt.setVar(p.Name.Value, tyAny)
			gt.line(fmt.Sprintf("var %s any", pName))
			gt.line(fmt.Sprintf("if len(_margs) > %d { %s = _margs[%d] }", idx, pName, idx))
			gt.line(fmt.Sprintf("_ = %s", pName))
		}
		if err := gt.emitBlockStatements(m.Body, tyAny); err != nil {
			gt.popScope()
			gt.inClass = prevInClass
			gt.popScope()
			return err
		}
		gt.line("return nil")
		gt.indent--
		gt.popScope()
		gt.line("}")
	}

	// Panggil konstruktor bangun(...) jika ada
	if cls.Constructor != nil {
		gt.line("_ctor := func(_cargs ...any) {")
		gt.pushScope()
		gt.indent++
		for idx, p := range cls.Constructor.Parameters {
			pName := safeIdent(p.Name.Value)
			gt.setVar(p.Name.Value, tyAny)
			gt.line(fmt.Sprintf("var %s any", pName))
			gt.line(fmt.Sprintf("if len(_cargs) > %d { %s = _cargs[%d] }", idx, pName, idx))
			gt.line(fmt.Sprintf("_ = %s", pName))
		}
		if err := gt.emitBlockStatements(cls.Constructor.Body, tyVoid); err != nil {
			gt.popScope()
			gt.inClass = prevInClass
			gt.popScope()
			return err
		}
		gt.indent--
		gt.popScope()
		gt.line("}")
		gt.line("_ctor(_args...)")
	}

	gt.inClass = prevInClass
	gt.popScope()

	gt.line("return _self")
	gt.indent--
	gt.line("}")
	return nil
}

func (gt *GoTranspiler) emitFunction(fn *ast.FunctionDecl, goName string) error {
	gt.pushScope()
	defer gt.popScope()

	var params []string
	for _, p := range fn.Parameters {
		pt := mapAnnotation(p.Type)
		gt.setVar(p.Name.Value, pt)
		params = append(params, fmt.Sprintf("%s %s", safeIdent(p.Name.Value), goTypeName(pt)))
	}

	rt := gt.funcReturn[goName]
	retSig := ""
	if rt != tyVoid {
		retSig = " " + goTypeName(rt)
	}
	gt.line(fmt.Sprintf("func %s(%s)%s {", safeIdent(goName), strings.Join(params, ", "), retSig))
	gt.indent++
	for _, p := range fn.Parameters {
		gt.line(fmt.Sprintf("_ = %s", safeIdent(p.Name.Value)))
	}
	if err := gt.emitBlockStatements(fn.Body, rt); err != nil {
		return err
	}
	if rt != tyVoid {
		switch rt {
		case tyInt:
			gt.line("return 0")
		case tyFloat:
			gt.line("return 0")
		case tyString:
			gt.line(`return ""`)
		case tyBool:
			gt.line("return false")
		default:
			gt.line("return nil")
		}
	}
	gt.indent--
	gt.line("}")
	return nil
}

func (gt *GoTranspiler) emitTopLevelInitOrStmt(stmt ast.Statement) error {
	switch s := stmt.(type) {
	case *ast.VarDecl:
		if s.Value != nil {
			exprCode, vt, err := gt.emitExpr(s.Value)
			if err != nil {
				return err
			}
			t, _ := gt.getVar(s.Name.Value)
			gt.line(fmt.Sprintf("%s = %s", safeIdent(s.Name.Value), gt.coerceExpr(exprCode, vt, t)))
		}
		gt.line(fmt.Sprintf("_ = %s", safeIdent(s.Name.Value)))
		return nil
	case *ast.ConstDecl:
		exprCode, vt, err := gt.emitExpr(s.Value)
		if err != nil {
			return err
		}
		t, _ := gt.getVar(s.Name.Value)
		gt.line(fmt.Sprintf("%s = %s", safeIdent(s.Name.Value), gt.coerceExpr(exprCode, vt, t)))
		gt.line(fmt.Sprintf("_ = %s", safeIdent(s.Name.Value)))
		return nil
	default:
		return gt.emitStmt(stmt, tyVoid)
	}
}

func (gt *GoTranspiler) emitBlockStatements(b *ast.BlockStmt, expectedRet gkuType) error {
	if b == nil {
		return nil
	}
	for _, s := range b.Statements {
		if err := gt.emitStmt(s, expectedRet); err != nil {
			return err
		}
	}
	return nil
}

func (gt *GoTranspiler) emitStmt(stmt ast.Statement, expectedRet gkuType) error {
	switch s := stmt.(type) {
	case *ast.VarDecl:
		t := mapAnnotation(s.Type)
		if s.Value != nil {
			valCode, valT, err := gt.emitExpr(s.Value)
			if err != nil {
				return err
			}
			if s.Type == nil {
				t = valT
			}
			gt.setVar(s.Name.Value, t)
			gt.line(fmt.Sprintf("var %s %s = %s", safeIdent(s.Name.Value), goTypeName(t), gt.coerceExpr(valCode, valT, t)))
		} else {
			gt.setVar(s.Name.Value, t)
			gt.line(fmt.Sprintf("var %s %s", safeIdent(s.Name.Value), goTypeName(t)))
		}
		gt.line(fmt.Sprintf("_ = %s", safeIdent(s.Name.Value)))
		return nil

	case *ast.ConstDecl:
		t := mapAnnotation(s.Type)
		valCode, valT, err := gt.emitExpr(s.Value)
		if err != nil {
			return err
		}
		if s.Type == nil {
			t = valT
		}
		gt.setVar(s.Name.Value, t)
		gt.line(fmt.Sprintf("var %s %s = %s", safeIdent(s.Name.Value), goTypeName(t), gt.coerceExpr(valCode, valT, t)))
		gt.line(fmt.Sprintf("_ = %s", safeIdent(s.Name.Value)))
		return nil

	case *ast.BlockStmt:
		gt.pushScope()
		gt.line("{")
		gt.indent++
		if err := gt.emitBlockStatements(s, expectedRet); err != nil {
			return err
		}
		gt.indent--
		gt.line("}")
		gt.popScope()
		return nil

	case *ast.IfStmt:
		condCode, condT, err := gt.emitExpr(s.Condition)
		if err != nil {
			return err
		}
		gt.line(fmt.Sprintf("if %s {", gt.toBoolExpr(condCode, condT)))
		gt.pushScope()
		gt.indent++
		if err := gt.emitBlockStatements(s.Consequence, expectedRet); err != nil {
			return err
		}
		gt.indent--
		gt.popScope()
		for _, ei := range s.ElseIfs {
			eiCode, eiT, err := gt.emitExpr(ei.Condition)
			if err != nil {
				return err
			}
			gt.line(fmt.Sprintf("} else if %s {", gt.toBoolExpr(eiCode, eiT)))
			gt.pushScope()
			gt.indent++
			if err := gt.emitBlockStatements(ei.Conseq, expectedRet); err != nil {
				return err
			}
			gt.indent--
			gt.popScope()
		}
		if s.Alternative != nil {
			gt.line("} else {")
			gt.pushScope()
			gt.indent++
			if err := gt.emitBlockStatements(s.Alternative, expectedRet); err != nil {
				return err
			}
			gt.indent--
			gt.popScope()
		}
		gt.line("}")
		return nil

	case *ast.WhileStmt:
		condCode, condT, err := gt.emitExpr(s.Condition)
		if err != nil {
			return err
		}
		gt.line(fmt.Sprintf("for %s {", gt.toBoolExpr(condCode, condT)))
		gt.pushScope()
		gt.indent++
		if err := gt.emitBlockStatements(s.Body, expectedRet); err != nil {
			return err
		}
		gt.indent--
		gt.popScope()
		gt.line("}")
		return nil

	case *ast.ForStmt:
		vName := safeIdent(s.Variable.Value)
		if re, ok := s.Iterable.(*ast.RangeExpr); ok {
			startCode, startT, err := gt.emitExpr(re.Start)
			if err != nil {
				return err
			}
			endCode, endT, err := gt.emitExpr(re.End)
			if err != nil {
				return err
			}
			gt.tempSeq++
			endVar := fmt.Sprintf("_gEnd%d", gt.tempSeq)
			gt.line(fmt.Sprintf("%s := %s", endVar, gt.coerceExpr(endCode, endT, tyInt)))
			gt.line(fmt.Sprintf("for %s := %s; %s <= %s; %s++ {", vName, gt.coerceExpr(startCode, startT, tyInt), vName, endVar, vName))
			gt.pushScope()
			gt.setVar(s.Variable.Value, tyInt)
			gt.indent++
			gt.line(fmt.Sprintf("_ = %s", vName))
			if err := gt.emitBlockStatements(s.Body, expectedRet); err != nil {
				return err
			}
			gt.indent--
			gt.popScope()
			gt.line("}")
			return nil
		}
		iterCode, _, err := gt.emitExpr(s.Iterable)
		if err != nil {
			return err
		}
		gt.line(fmt.Sprintf("for _, %s := range _gSlice(%s) {", vName, iterCode))
		gt.pushScope()
		gt.setVar(s.Variable.Value, tyAny)
		gt.indent++
		gt.line(fmt.Sprintf("_ = %s", vName))
		if err := gt.emitBlockStatements(s.Body, expectedRet); err != nil {
			return err
		}
		gt.indent--
		gt.popScope()
		gt.line("}")
		return nil

	case *ast.TryCatchStmt:
		gt.line("func() {")
		gt.indent++
		if s.FinallyBlock != nil {
			gt.line("defer func() {")
			gt.pushScope()
			gt.indent++
			if err := gt.emitBlockStatements(s.FinallyBlock, tyVoid); err != nil {
				return err
			}
			gt.indent--
			gt.popScope()
			gt.line("}()")
		}
		if s.CatchBlock != nil {
			gt.line("defer func() {")
			gt.indent++
			gt.line("if _rec := recover(); _rec != nil {")
			gt.pushScope()
			gt.indent++
			if s.CatchVar != nil {
				cVar := safeIdent(s.CatchVar.Value)
				gt.setVar(s.CatchVar.Value, tyAny)
				gt.line(fmt.Sprintf("var %s any = _rec", cVar))
				gt.line(fmt.Sprintf("_ = %s", cVar))
			} else {
				gt.line("_ = _rec")
			}
			if err := gt.emitBlockStatements(s.CatchBlock, tyVoid); err != nil {
				return err
			}
			gt.indent--
			gt.popScope()
			gt.line("}")
			gt.indent--
			gt.line("}()")
		}
		gt.pushScope()
		if err := gt.emitBlockStatements(s.TryBlock, tyVoid); err != nil {
			return err
		}
		gt.popScope()
		gt.indent--
		gt.line("}()")
		return nil

	case *ast.ThrowStmt:
		valCode, _, err := gt.emitExpr(s.Value)
		if err != nil {
			return err
		}
		gt.line(fmt.Sprintf("panic(%s)", valCode))
		return nil

	case *ast.GoStmt:
		callCode, _, err := gt.emitExpr(s.Call)
		if err != nil {
			return err
		}
		gt.line(fmt.Sprintf("go func() { _ = %s }()", callCode))
		return nil

	case *ast.ReturnStmt:
		if expectedRet == tyVoid {
			gt.line("return")
			return nil
		}
		if s.Value == nil {
			switch expectedRet {
			case tyInt:
				gt.line("return 0")
			case tyFloat:
				gt.line("return 0")
			case tyString:
				gt.line(`return ""`)
			case tyBool:
				gt.line("return false")
			default:
				gt.line("return nil")
			}
			return nil
		}
		valCode, valT, err := gt.emitExpr(s.Value)
		if err != nil {
			return err
		}
		gt.line(fmt.Sprintf("return %s", gt.coerceExpr(valCode, valT, expectedRet)))
		return nil

	case *ast.BreakStmt:
		gt.line("break")
		return nil

	case *ast.ContinueStmt:
		gt.line("continue")
		return nil

	case *ast.PrintStmt:
		var args []string
		for _, a := range s.Arguments {
			ac, _, err := gt.emitExpr(a)
			if err != nil {
				return err
			}
			args = append(args, fmt.Sprintf("_gStr(%s)", ac))
		}
		if len(args) == 0 {
			gt.line("fmt.Println()")
		} else {
			gt.line(fmt.Sprintf("fmt.Println(%s)", strings.Join(args, ", ")))
		}
		return nil

	case *ast.ExprStmt:
		if ae, ok := s.Expression.(*ast.AssignExpr); ok {
			return gt.emitAssignStmt(ae)
		}
		code, _, err := gt.emitExpr(s.Expression)
		if err != nil {
			return err
		}
		gt.line(fmt.Sprintf("_ = %s", code))
		return nil

	default:
		return fmt.Errorf("pernyataan AST %T belum didukung pada target Go", stmt)
	}
}

func (gt *GoTranspiler) emitAssignStmt(ae *ast.AssignExpr) error {
	valCode, valT, err := gt.emitExpr(ae.Value)
	if err != nil {
		return err
	}
	if id, ok := ae.Left.(*ast.Identifier); ok {
		lhsT, exists := gt.getVar(id.Value)
		lhsName := safeIdent(id.Value)
		if !exists {
			gt.setVar(id.Value, valT)
			gt.line(fmt.Sprintf("var %s %s = %s", lhsName, goTypeName(valT), valCode))
			gt.line(fmt.Sprintf("_ = %s", lhsName))
			return nil
		}
		if ae.Operator == "=" {
			gt.line(fmt.Sprintf("%s = %s", lhsName, gt.coerceExpr(valCode, valT, lhsT)))
			return nil
		}
		if (lhsT == tyInt && valT == tyInt) || (lhsT == tyFloat && (valT == tyFloat || valT == tyInt)) || (lhsT == tyString && ae.Operator == "+=") {
			gt.line(fmt.Sprintf("%s %s %s", lhsName, ae.Operator, gt.coerceExpr(valCode, valT, lhsT)))
			return nil
		}
		op := strings.TrimSuffix(ae.Operator, "=")
		helper := map[string]string{"+": "_gAdd", "-": "_gSub", "*": "_gMul", "/": "_gDiv"}[op]
		gt.line(fmt.Sprintf("%s = %s(%s(%s, %s))", lhsName, castPrefix(lhsT), helper, lhsName, valCode))
		return nil
	}
	if me, ok := ae.Left.(*ast.MemberExpr); ok {
		objCode, _, err := gt.emitExpr(me.Object)
		if err != nil {
			return err
		}
		if ae.Operator == "=" {
			gt.line(fmt.Sprintf("_gSetMember(%s, %q, %s)", objCode, me.Property, valCode))
			return nil
		}
		op := strings.TrimSuffix(ae.Operator, "=")
		helper := map[string]string{"+": "_gAdd", "-": "_gSub", "*": "_gMul", "/": "_gDiv"}[op]
		gt.line(fmt.Sprintf("_gSetMember(%s, %q, %s(_gGetMember(%s, %q), %s))", objCode, me.Property, helper, objCode, me.Property, valCode))
		return nil
	}
	if ie, ok := ae.Left.(*ast.IndexExpr); ok {
		leftCode, _, err := gt.emitExpr(ie.Left)
		if err != nil {
			return err
		}
		idxCode, _, err := gt.emitExpr(ie.Index)
		if err != nil {
			return err
		}
		if ae.Operator == "=" {
			gt.line(fmt.Sprintf("_gSetIndex(%s, %s, %s)", leftCode, idxCode, valCode))
			return nil
		}
		op := strings.TrimSuffix(ae.Operator, "=")
		helper := map[string]string{"+": "_gAdd", "-": "_gSub", "*": "_gMul", "/": "_gDiv"}[op]
		gt.line(fmt.Sprintf("_gSetIndex(%s, %s, %s(_gIndex(%s, %s), %s))", leftCode, idxCode, helper, leftCode, idxCode, valCode))
		return nil
	}
	return fmt.Errorf("target assignment %T belum didukung pada target Go", ae.Left)
}

func castPrefix(t gkuType) string {
	switch t {
	case tyInt:
		return "_gInt"
	case tyFloat:
		return "_gFloat"
	case tyString:
		return "_gStr"
	case tyBool:
		return "_gBool"
	default:
		return ""
	}
}

func (gt *GoTranspiler) coerceExpr(code string, from, to gkuType) string {
	if to == tyAny || from == to {
		return code
	}
	switch to {
	case tyInt:
		return fmt.Sprintf("_gInt(%s)", code)
	case tyFloat:
		if from == tyInt {
			return fmt.Sprintf("float64(%s)", code)
		}
		return fmt.Sprintf("_gFloat(%s)", code)
	case tyString:
		return fmt.Sprintf("_gStr(%s)", code)
	case tyBool:
		return fmt.Sprintf("_gBool(%s)", code)
	default:
		return code
	}
}

func (gt *GoTranspiler) toBoolExpr(code string, t gkuType) string {
	if t == tyBool {
		return code
	}
	return fmt.Sprintf("_gBool(%s)", code)
}

func (gt *GoTranspiler) inferExprType(expr ast.Expression) gkuType {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return tyInt
	case *ast.FloatLiteral:
		return tyFloat
	case *ast.StringLiteral:
		return tyString
	case *ast.BooleanLiteral:
		return tyBool
	case *ast.Identifier:
		if t, ok := gt.getVar(e.Value); ok {
			return t
		}
		return tyAny
	case *ast.CallExpr:
		if id, ok := e.Function.(*ast.Identifier); ok {
			if rt, ok := gt.funcReturn[id.Value]; ok {
				return rt
			}
		}
		return tyAny
	case *ast.BinaryExpr:
		switch e.Operator {
		case "==", "!=", "<", "<=", ">", ">=", "&&", "||":
			return tyBool
		}
		lt := gt.inferExprType(e.Left)
		rt := gt.inferExprType(e.Right)
		if lt == tyInt && rt == tyInt {
			return tyInt
		}
		if (lt == tyFloat || lt == tyInt) && (rt == tyFloat || rt == tyInt) && (lt == tyFloat || rt == tyFloat) {
			return tyFloat
		}
		if e.Operator == "+" && (lt == tyString || rt == tyString) {
			return tyString
		}
		return tyAny
	default:
		return tyAny
	}
}

func (gt *GoTranspiler) emitExpr(expr ast.Expression) (string, gkuType, error) {
	switch e := expr.(type) {
	case *ast.Identifier:
		t, _ := gt.getVar(e.Value)
		return safeIdent(e.Value), t, nil
	case *ast.IntegerLiteral:
		return fmt.Sprintf("int64(%d)", e.Value), tyInt, nil
	case *ast.FloatLiteral:
		return fmt.Sprintf("float64(%s)", strconv.FormatFloat(e.Value, 'g', -1, 64)), tyFloat, nil
	case *ast.StringLiteral:
		return strconv.Quote(e.Value), tyString, nil
	case *ast.CharLiteral:
		return fmt.Sprintf("int64(%d)", e.Value), tyInt, nil
	case *ast.BooleanLiteral:
		if e.Value {
			return "true", tyBool, nil
		}
		return "false", tyBool, nil
	case *ast.NullLiteral:
		return "nil", tyAny, nil

	case *ast.UnaryExpr:
		rc, rt, err := gt.emitExpr(e.Right)
		if err != nil {
			return "", tyAny, err
		}
		switch e.Operator {
		case "!":
			return fmt.Sprintf("(!%s)", gt.toBoolExpr(rc, rt)), tyBool, nil
		case "-":
			if rt == tyInt || rt == tyFloat {
				return fmt.Sprintf("(-%s)", rc), rt, nil
			}
			return fmt.Sprintf("_gSub(int64(0), %s)", rc), tyAny, nil
		default:
			return rc, rt, nil
		}

	case *ast.BinaryExpr:
		lc, lt, err := gt.emitExpr(e.Left)
		if err != nil {
			return "", tyAny, err
		}
		rc, rt, err := gt.emitExpr(e.Right)
		if err != nil {
			return "", tyAny, err
		}
		switch e.Operator {
		case "&&", "||":
			return fmt.Sprintf("(%s %s %s)", gt.toBoolExpr(lc, lt), e.Operator, gt.toBoolExpr(rc, rt)), tyBool, nil
		case "==", "!=", "<", "<=", ">", ">=":
			if (lt == tyInt && rt == tyInt) || (lt == tyFloat && rt == tyFloat) || (lt == tyString && rt == tyString) || (lt == tyBool && rt == tyBool && (e.Operator == "==" || e.Operator == "!=")) {
				return fmt.Sprintf("(%s %s %s)", lc, e.Operator, rc), tyBool, nil
			}
			if (lt == tyInt && rt == tyFloat) || (lt == tyFloat && rt == tyInt) {
				return fmt.Sprintf("(float64(%s) %s float64(%s))", lc, e.Operator, rc), tyBool, nil
			}
			switch e.Operator {
			case "==":
				return fmt.Sprintf("_gEq(%s, %s)", lc, rc), tyBool, nil
			case "!=":
				return fmt.Sprintf("(!_gEq(%s, %s))", lc, rc), tyBool, nil
			default:
				return fmt.Sprintf("_gCmp(%s, %s, %q)", lc, rc, e.Operator), tyBool, nil
			}
		case "+", "-", "*", "/", "%":
			if lt == tyInt && rt == tyInt {
				return fmt.Sprintf("(%s %s %s)", lc, e.Operator, rc), tyInt, nil
			}
			if (lt == tyFloat || lt == tyInt) && (rt == tyFloat || rt == tyInt) && (lt == tyFloat || rt == tyFloat) && e.Operator != "%" {
				return fmt.Sprintf("(float64(%s) %s float64(%s))", lc, e.Operator, rc), tyFloat, nil
			}
			if e.Operator == "+" && (lt == tyString || rt == tyString) {
				return fmt.Sprintf("(_gStr(%s) + _gStr(%s))", lc, rc), tyString, nil
			}
			fn := map[string]string{"+": "_gAdd", "-": "_gSub", "*": "_gMul", "/": "_gDiv", "%": "_gMod"}[e.Operator]
			return fmt.Sprintf("%s(%s, %s)", fn, lc, rc), tyAny, nil
		default:
			return "", tyAny, fmt.Errorf("operator biner '%s' belum didukung di target Go", e.Operator)
		}

	case *ast.FunctionLiteral:
		var buf strings.Builder
		gt.pushScope()
		buf.WriteString("func(_fargs ...any) any {\n")
		for idx, p := range e.Parameters {
			pName := safeIdent(p.Name.Value)
			gt.setVar(p.Name.Value, tyAny)
			buf.WriteString(fmt.Sprintf("\tvar %s any\n", pName))
			buf.WriteString(fmt.Sprintf("\tif len(_fargs) > %d { %s = _fargs[%d] }\n", idx, pName, idx))
			buf.WriteString(fmt.Sprintf("\t_ = %s\n", pName))
		}
		savedSb := gt.sb
		savedIndent := gt.indent
		gt.sb = strings.Builder{}
		gt.indent = 1
		if err := gt.emitBlockStatements(e.Body, tyAny); err != nil {
			gt.sb = savedSb
			gt.indent = savedIndent
			gt.popScope()
			return "", tyAny, err
		}
		buf.WriteString(gt.sb.String())
		buf.WriteString("\treturn nil\n}")
		gt.sb = savedSb
		gt.indent = savedIndent
		gt.popScope()
		return buf.String(), tyAny, nil

	case *ast.CallExpr:
		var args []string
		var argTypes []gkuType
		for _, a := range e.Arguments {
			ac, at, err := gt.emitExpr(a)
			if err != nil {
				return "", tyAny, err
			}
			args = append(args, ac)
			argTypes = append(argTypes, at)
		}
		if id, ok := e.Function.(*ast.Identifier); ok {
			targetName := id.Value
			if gt.currentMod != "" {
				if rn, ok := gt.modRename[gt.currentMod][id.Value]; ok {
					targetName = rn
				}
			}
			if gt.funcSet[targetName] || gt.classSet[targetName] {
				if gt.funcSet[targetName] {
					pts := gt.funcParams[targetName]
					for i := range args {
						if i < len(pts) {
							args[i] = gt.coerceExpr(args[i], argTypes[i], pts[i])
						}
					}
				}
				rt := gt.funcReturn[targetName]
				return fmt.Sprintf("%s(%s)", safeIdent(targetName), strings.Join(args, ", ")), rt, nil
			}
			// Pemanggilan fungsi dalam variabel/closure (mis. mwFn(reqDummy, res))
			return fmt.Sprintf("_gCall(%s%s)", safeIdent(id.Value), joinCommaArgs(args)), tyAny, nil
		}
		if me, ok := e.Function.(*ast.MemberExpr); ok {
			objCode, _, err := gt.emitExpr(me.Object)
			if err != nil {
				return "", tyAny, err
			}
			return fmt.Sprintf("_gCallMember(%s, %q%s)", objCode, me.Property, joinCommaArgs(args)), tyAny, nil
		}
		fnCode, _, err := gt.emitExpr(e.Function)
		if err != nil {
			return "", tyAny, err
		}
		return fmt.Sprintf("_gCall(%s%s)", fnCode, joinCommaArgs(args)), tyAny, nil

	case *ast.MemberExpr:
		objCode, _, err := gt.emitExpr(e.Object)
		if err != nil {
			return "", tyAny, err
		}
		return fmt.Sprintf("_gGetMember(%s, %q)", objCode, e.Property), tyAny, nil

	case *ast.ArrayLiteral:
		var els []string
		for _, el := range e.Elements {
			ec, _, err := gt.emitExpr(el)
			if err != nil {
				return "", tyAny, err
			}
			els = append(els, ec)
		}
		return fmt.Sprintf("[]any{%s}", strings.Join(els, ", ")), tyAny, nil

	case *ast.MapLiteral:
		var pairs []string
		for _, pair := range e.Pairs {
			kc, _, err := gt.emitExpr(pair.Key)
			if err != nil {
				return "", tyAny, err
			}
			vc, _, err := gt.emitExpr(pair.Value)
			if err != nil {
				return "", tyAny, err
			}
			pairs = append(pairs, fmt.Sprintf("_gStr(%s): %s", kc, vc))
		}
		return fmt.Sprintf("map[string]any{%s}", strings.Join(pairs, ", ")), tyAny, nil

	case *ast.IndexExpr:
		lc, _, err := gt.emitExpr(e.Left)
		if err != nil {
			return "", tyAny, err
		}
		ic, _, err := gt.emitExpr(e.Index)
		if err != nil {
			return "", tyAny, err
		}
		return fmt.Sprintf("_gIndex(%s, %s)", lc, ic), tyAny, nil

	default:
		return "", tyAny, fmt.Errorf("ekspresi AST %T belum didukung pada target Go", expr)
	}
}

func joinCommaArgs(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return ", " + strings.Join(args, ", ")
}

func findBootstrapCompilerGoDir() string {
	candidates := []string{}
	if cwd, err := os.Getwd(); err == nil {
		dir := cwd
		for i := 0; i < 6; i++ {
			candidates = append(candidates,
				filepath.Join(dir, "bootstrap", "compiler-go"),
				filepath.Join(dir, "Garudaku-Language", "bootstrap", "compiler-go"),
			)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "..", "bootstrap", "compiler-go"),
			filepath.Join(exeDir, "..", "..", "bootstrap", "compiler-go"),
		)
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "go.mod")); err == nil {
			if abs, err := filepath.Abs(c); err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

// BuildGoBinary mengompilasi AST Garudaku menjadi binary native lewat Go compiler.
func BuildGoBinary(program *ast.Program, outputPath string, emitGoOnly bool, baseDir ...string) error {
	gt := NewGoTranspiler()
	if len(baseDir) > 0 && baseDir[0] != "" {
		gt.baseDir = baseDir[0]
	}
	goSrc, err := gt.Transpile(program)
	if err != nil {
		return err
	}

	absOut, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(absOut); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0755)
	}

	if emitGoOnly {
		return os.WriteFile(absOut, []byte(goSrc), 0644)
	}

	tmpDir, err := os.MkdirTemp("", "garudaku_go_build_*")
	if err != nil {
		return fmt.Errorf("gagal membuat direktori sementara build Go: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	goMod := "module garudaku_app\n\ngo 1.21\n"
	if len(gt.stdlibMods) > 0 {
		bootDir := findBootstrapCompilerGoDir()
		if bootDir == "" {
			return fmt.Errorf("direktori bootstrap/compiler-go tidak ditemukan untuk menautkan stdlib")
		}
		goMod += fmt.Sprintf("\nrequire garudaku/bootstrap v0.0.0\nreplace garudaku/bootstrap => %q\n", filepath.ToSlash(bootDir))
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(goSrc), 0644); err != nil {
		return err
	}

	cmd := exec.Command("go", "build", "-mod=mod", "-ldflags=-s -w", "-o", absOut, ".")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kompilasi Go gagal: %v\n%s", err, string(out))
	}
	return nil
}

const goRuntimeHelpers = `type _gObj struct {
	Class   string
	Fields  map[string]any
	Methods map[string]func(...any) any
}

func _gWrapCallable(fn any) func(...any) any {
	if f, ok := fn.(func(...any) any); ok {
		return f
	}
	rv := reflect.ValueOf(fn)
	return func(args ...any) any {
		rt := rv.Type()
		in := make([]reflect.Value, rt.NumIn())
		for i := 0; i < rt.NumIn(); i++ {
			pt := rt.In(i)
			var val any
			if i < len(args) {
				val = args[i]
			}
			if val == nil {
				in[i] = reflect.Zero(pt)
			} else if reflect.TypeOf(val).AssignableTo(pt) {
				in[i] = reflect.ValueOf(val)
			} else {
				switch pt.Kind() {
				case reflect.Int64:
					in[i] = reflect.ValueOf(_gInt(val))
				case reflect.Float64:
					in[i] = reflect.ValueOf(_gFloat(val))
				case reflect.String:
					in[i] = reflect.ValueOf(_gStr(val))
				case reflect.Bool:
					in[i] = reflect.ValueOf(_gBool(val))
				default:
					in[i] = reflect.Zero(pt)
				}
			}
		}
		res := rv.Call(in)
		if len(res) == 0 {
			return nil
		}
		return res[0].Interface()
	}
}

func _gCall(fn any, args ...any) any {
	if fn == nil {
		return nil
	}
	if f, ok := fn.(func(...any) any); ok {
		return f(args...)
	}
	return _gWrapCallable(fn)(args...)
}

func _gGetMember(obj any, prop string) any {
	if obj == nil {
		return nil
	}
	switch o := obj.(type) {
	case *_gObj:
		if v, ok := o.Fields[prop]; ok {
			return v
		}
		if m, ok := o.Methods[prop]; ok {
			return m
		}
		return nil
	case map[string]any:
		return o[prop]
	default:
		return nil
	}
}

func _gSetMember(obj any, prop string, val any) {
	switch o := obj.(type) {
	case *_gObj:
		o.Fields[prop] = val
	case map[string]any:
		o[prop] = val
	}
}

func _gCallMember(obj any, prop string, args ...any) any {
	if obj == nil {
		return nil
	}
	switch o := obj.(type) {
	case *_gObj:
		if m, ok := o.Methods[prop]; ok {
			return m(args...)
		}
		if f, ok := o.Fields[prop]; ok {
			return _gCall(f, args...)
		}
	case map[string]any:
		if fn, ok := o[prop]; ok {
			return _gCall(fn, args...)
		}
	}
	return nil
}

func _gInt(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	case bool:
		if x {
			return 1
		}
		return 0
	default:
		return 0
	}
}

func _gFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	default:
		return 0
	}
}

func _gStr(v any) string {
	if v == nil {
		return "kosong"
	}
	switch x := v.(type) {
	case string:
		return x
	case bool:
		if x {
			return "benar"
		}
		return "salah"
	default:
		return fmt.Sprint(x)
	}
}

func _gBool(v any) bool {
	if v == nil {
		return false
	}
	switch x := v.(type) {
	case bool:
		return x
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	default:
		return true
	}
}

func _gAdd(a, b any) any {
	if sa, ok := a.(string); ok {
		return sa + _gStr(b)
	}
	if sb, ok := b.(string); ok {
		return _gStr(a) + sb
	}
	if _, ok := a.(float64); ok {
		return _gFloat(a) + _gFloat(b)
	}
	if _, ok := b.(float64); ok {
		return _gFloat(a) + _gFloat(b)
	}
	return _gInt(a) + _gInt(b)
}

func _gSub(a, b any) any {
	if _, ok := a.(float64); ok {
		return _gFloat(a) - _gFloat(b)
	}
	if _, ok := b.(float64); ok {
		return _gFloat(a) - _gFloat(b)
	}
	return _gInt(a) - _gInt(b)
}

func _gMul(a, b any) any {
	if _, ok := a.(float64); ok {
		return _gFloat(a) * _gFloat(b)
	}
	if _, ok := b.(float64); ok {
		return _gFloat(a) * _gFloat(b)
	}
	return _gInt(a) * _gInt(b)
}

func _gDiv(a, b any) any {
	if _, ok := a.(float64); ok {
		return _gFloat(a) / _gFloat(b)
	}
	if _, ok := b.(float64); ok {
		return _gFloat(a) / _gFloat(b)
	}
	return _gInt(a) / _gInt(b)
}

func _gMod(a, b any) any {
	return _gInt(a) % _gInt(b)
}

func _gEq(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	switch x := a.(type) {
	case int64:
		return x == _gInt(b)
	case float64:
		return x == _gFloat(b)
	case string:
		return x == _gStr(b)
	case bool:
		return x == _gBool(b)
	default:
		return fmt.Sprint(a) == fmt.Sprint(b)
	}
}

func _gCmp(a, b any, op string) bool {
	fa, fb := _gFloat(a), _gFloat(b)
	switch op {
	case "<":
		return fa < fb
	case "<=":
		return fa <= fb
	case ">":
		return fa > fb
	case ">=":
		return fa >= fb
	default:
		return false
	}
}

func _gSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func _gIndex(col, idx any) any {
	switch c := col.(type) {
	case []any:
		i := int(_gInt(idx))
		if i >= 0 && i < len(c) {
			return c[i]
		}
		return nil
	case map[string]any:
		return c[_gStr(idx)]
	default:
		return nil
	}
}

func _gSetIndex(col, idx, val any) {
	switch c := col.(type) {
	case []any:
		i := int(_gInt(idx))
		if i >= 0 && i < len(c) {
			c[i] = val
		}
	case map[string]any:
		c[_gStr(idx)] = val
	}
}
`

const goStdlibBridge = `func _gLoadStdlib(name string) map[string]any {
	mod := stdlib.GetModule(name)
	res := make(map[string]any)
	if mod == nil {
		return res
	}
	for k, v := range mod.Members {
		switch fn := v.(type) {
		case stdlib.BuiltinFunction:
			bf := fn
			res[k] = func(args ...any) any {
				out, err := bf(args)
				if err != nil {
					panic(err)
				}
				return out
			}
		default:
			res[k] = v
		}
	}
	return res
}
`
