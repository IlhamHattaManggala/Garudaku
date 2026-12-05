package semantic

import (
	"fmt"
	"os"
	"path/filepath"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/stdlib"
	"garudaku/bootstrap/internal/types"
)

// Analyzer menjalankan analisis semantik, validasi cakupan, dan pemeriksaan tipe data.
type Analyzer struct {
	reporter     *diagnostics.Reporter
	currentScope *Scope
	currentFunc  *types.FungsiType
	loopDepth    int
	exprTypes    map[ast.Expression]types.Type
}

// NewAnalyzer menginisialisasi penganalisis semantik baru dengan cakupan global.
func NewAnalyzer(reporter *diagnostics.Reporter) *Analyzer {
	globalScope := NewScope(nil)

	// Registrasi fungsi bawaan global
	globalScope.Define(&Symbol{
		Name: "tampilkan",
		Kind: SymbolFunc,
		Type: &types.FungsiType{
			Params:     []types.Type{types.Bebas},
			ReturnType: types.Kosong,
		},
		IsConstant: true,
	})

	globalScope.Define(&Symbol{
		Name: "tegaskan",
		Kind: SymbolFunc,
		Type: &types.FungsiType{
			Params:     []types.Type{types.Bebas, types.Bebas},
			ReturnType: types.Kosong,
		},
		IsConstant: true,
	})

	return &Analyzer{
		reporter:     reporter,
		currentScope: globalScope,
		exprTypes:    make(map[ast.Expression]types.Type),
	}
}

// ExprType mengembalikan tipe ekspresi yang telah dianalisis.
func (a *Analyzer) ExprType(expr ast.Expression) types.Type {
	return a.exprTypes[expr]
}

// ResetReporter memperbarui reporter diagnostik (berguna untuk sesi interaktif seperti REPL).
func (a *Analyzer) ResetReporter(reporter *diagnostics.Reporter) {
	a.reporter = reporter
}

// Analyze menganalisis seluruh pohon sintaksis program.
func (a *Analyzer) Analyze(program *ast.Program) {
	for _, stmt := range program.Pernyataan {
		a.analyzeStatement(stmt)
	}
}

func (a *Analyzer) enterScope() {
	a.currentScope = NewScope(a.currentScope)
}

func (a *Analyzer) exitScope() {
	if a.currentScope.Parent != nil {
		a.currentScope = a.currentScope.Parent
	}
}

// analyzeStatement menganalisis pernyataan deklarasi dan kontrol.
func (a *Analyzer) analyzeStatement(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.VarDecl:
		a.analyzeVarDecl(s)
	case *ast.ConstDecl:
		a.analyzeConstDecl(s)
	case *ast.FunctionDecl:
		a.analyzeFunctionDecl(s)
	case *ast.IfStmt:
		a.analyzeIfStmt(s)
	case *ast.WhileStmt:
		a.analyzeWhileStmt(s)
	case *ast.ForStmt:
		a.analyzeForStmt(s)
	case *ast.ReturnStmt:
		a.analyzeReturnStmt(s)
	case *ast.BreakStmt:
		a.analyzeBreakStmt(s)
	case *ast.ContinueStmt:
		a.analyzeContinueStmt(s)
	case *ast.PrintStmt:
		a.analyzePrintStmt(s)
	case *ast.BlockStmt:
		a.analyzeBlockStmt(s)
	case *ast.ExprStmt:
		a.analyzeExpression(s.Expression)
	case *ast.ImportDecl:
		a.analyzeImportDecl(s)
	case *ast.ClassDecl:
		a.analyzeClassDecl(s)
	case *ast.TryCatchStmt:
		a.analyzeTryCatchStmt(s)
	case *ast.ThrowStmt:
		a.analyzeExpression(s.Value)
	case *ast.GoStmt:
		a.analyzeExpression(s.Call)
	case *ast.TundaStmt:
		a.analyzeTundaStmt(s)
	case *ast.PilihanDecl:
		a.analyzePilihanDecl(s)
	case *ast.CocokkanStmt:
		a.analyzeCocokkanStmt(s)
	case *ast.DestructureArrayStmt:
		a.analyzeDestructureArray(s)
	case *ast.DestructureMapStmt:
		a.analyzeDestructureMap(s)
	}
}

func (a *Analyzer) analyzeTundaStmt(t *ast.TundaStmt) {
	a.analyzeExpression(t.Call)
}

func (a *Analyzer) analyzePilihanDecl(p *ast.PilihanDecl) {
	a.currentScope.Define(&Symbol{
		Name:       p.Name.Value,
		Kind:       SymbolConst,
		Type:       types.Bebas,
		Position:   p.Posisi(),
		IsConstant: true,
	})
	for _, v := range p.Variants {
		a.currentScope.Define(&Symbol{
			Name:       v.Value,
			Kind:       SymbolConst,
			Type:       types.Teks,
			Position:   v.Posisi(),
			IsConstant: true,
		})
	}
}

func (a *Analyzer) analyzeCocokkanStmt(c *ast.CocokkanStmt) {
	a.analyzeExpression(c.Target)
	for _, k := range c.Cases {
		a.analyzeExpression(k.Pattern)
		a.analyzeStatement(k.Body)
	}
	if c.Default != nil {
		a.analyzeStatement(c.Default)
	}
}

func (a *Analyzer) analyzeDestructureArray(d *ast.DestructureArrayStmt) {
	a.analyzeExpression(d.Value)
	for _, ident := range d.Names {
		a.currentScope.Define(&Symbol{
			Name:       ident.Value,
			Kind:       SymbolVar,
			Type:       types.Bebas,
			Position:   ident.Posisi(),
			IsConstant: false,
		})
	}
}

func (a *Analyzer) analyzeDestructureMap(d *ast.DestructureMapStmt) {
	a.analyzeExpression(d.Value)
	for _, ident := range d.Names {
		a.currentScope.Define(&Symbol{
			Name:       ident.Value,
			Kind:       SymbolVar,
			Type:       types.Bebas,
			Position:   ident.Posisi(),
			IsConstant: false,
		})
	}
}

func (a *Analyzer) analyzeClassDecl(c *ast.ClassDecl) {
	a.currentScope.Define(&Symbol{
		Name:       c.Name.Value,
		Kind:       SymbolClass,
		Type:       types.Bebas,
		IsConstant: true,
	})

	a.enterScope()
	defer a.exitScope()

	// Daftarkan 'ini' sebagai objek referensi dalam ruang lingkup kelas
	a.currentScope.Define(&Symbol{
		Name: "ini",
		Kind: SymbolVar,
		Type: types.Bebas,
	})

	for _, field := range c.Fields {
		a.analyzeVarDecl(field)
	}

	if c.Constructor != nil {
		a.enterScope()
		a.currentScope.Define(&Symbol{
			Name: "ini",
			Kind: SymbolVar,
			Type: types.Bebas,
		})
		for _, p := range c.Constructor.Parameters {
			var paramType types.Type = types.Bebas
			if p.Type != nil {
				paramType = a.resolveTypeAnnotation(p.Type)
			}
			a.currentScope.Define(&Symbol{
				Name: p.Name.Value,
				Kind: SymbolVar,
				Type: paramType,
			})
		}
		a.analyzeBlockStmt(c.Constructor.Body)
		a.exitScope()
	}

	for _, m := range c.Methods {
		a.analyzeFunctionDecl(m)
	}
}

func resolveModulePath(name string) string {
	candidates := []string{
		name + ".gku",
		filepath.Join("model", name+".gku"),
		filepath.Join("kendali", name+".gku"),
		filepath.Join("pasokan", name+".gku"),
		filepath.Join("layanan", name+".gku"),
		filepath.Join("gerbang", name+".gku"),
		filepath.Join("migrasi", name+".gku"),
		filepath.Join("rute", name+".gku"),
		filepath.Join("sumber", name+".gku"),
		filepath.Join("sumber", "model", name+".gku"),
		filepath.Join("sumber", "kendali", name+".gku"),
		filepath.Join("sumber", "pasokan", name+".gku"),
		filepath.Join("sumber", "layanan", name+".gku"),
		filepath.Join("sumber", "gerbang", name+".gku"),
		filepath.Join("sumber", "migrasi", name+".gku"),
		filepath.Join("sumber", "rute", name+".gku"),
		filepath.Join("sumber", "sumber", name+".gku"),
		filepath.Join("pustaka", name+".gku"),
		filepath.Join("..", "pustaka", name+".gku"),
		filepath.Join("..", "..", "pustaka", name+".gku"),
		filepath.Join("lib", name+".gku"),
		filepath.Join("..", "lib", name+".gku"),
		filepath.Join("compiler", name+".gku"),
		filepath.Join("compiler", "frontend", name+".gku"),
		filepath.Join("compiler", "frontend", "lexer", name+".gku"),
		filepath.Join("compiler", "frontend", "parser", name+".gku"),
		filepath.Join("compiler", "frontend", "ast", name+".gku"),
		filepath.Join("compiler", "frontend", "semantik", name+".gku"),
		filepath.Join("compiler", "backend", name+".gku"),
		filepath.Join("compiler", "backend", "native", name+".gku"),
		filepath.Join("compiler", "backend", "perantara", name+".gku"),
		filepath.Join("compiler", "perkakas", name+".gku"),
		filepath.Join("compiler", "evaluator", name+".gku"),
	}

	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		candidates = append(candidates,
			filepath.Join(exeDir, "pustaka", name+".gku"),
			filepath.Join(exeDir, "..", "pustaka", name+".gku"),
			filepath.Join(exeDir, "lib", name+".gku"),
			filepath.Join(exeDir, "..", "lib", name+".gku"),
		)
	}

	if gHome := os.Getenv("GARUDAKU_HOME"); gHome != "" {
		candidates = append(candidates,
			filepath.Join(gHome, "pustaka", name+".gku"),
			filepath.Join(gHome, "lib", name+".gku"),
		)
	}

	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}

	searchRoots := []string{"model", "kendali", "pasokan", "layanan", "gerbang", "migrasi", "rute", "sumber", "compiler", "pustaka", "lib", "../pustaka"}
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		searchRoots = append(searchRoots,
			filepath.Join(exeDir, "pustaka"),
			filepath.Join(exeDir, "..", "pustaka"),
		)
	}
	if gHome := os.Getenv("GARUDAKU_HOME"); gHome != "" {
		searchRoots = append(searchRoots, filepath.Join(gHome, "pustaka"))
	}

	for _, root := range searchRoots {
		var found string
		_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if !info.IsDir() && info.Name() == name+".gku" {
				found = path
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

func (a *Analyzer) analyzeImportDecl(i *ast.ImportDecl) {
	if !stdlib.IsBuiltin(i.Module.Value) {
		p := resolveModulePath(i.Module.Value)
		if p == "" {
			a.reporter.AddError(i.Posisi(), fmt.Sprintf("Modul '%s' tidak ditemukan dalam pustaka standar atau direktori berkas Garudaku", i.Module.Value))
			return
		}
		// Ekspor simbol publik modul (kelas, fungsi, konstanta) ke scope saat ini
		if data, err := os.ReadFile(p); err == nil {
			repMod := diagnostics.NewReporter(p, string(data))
			lexMod := lexer.NewLexer(p, string(data), repMod)
			pMod := parser.NewParser(lexMod, repMod)
			progMod := pMod.ParseProgram()
			for _, stmt := range progMod.Pernyataan {
				switch s := stmt.(type) {
				case *ast.ClassDecl:
					a.currentScope.Define(&Symbol{
						Name:       s.Name.Value,
						Kind:       SymbolClass,
						Type:       types.Bebas,
						Position:   s.Posisi(),
						IsConstant: true,
					})
				case *ast.FunctionDecl:
					a.currentScope.Define(&Symbol{
						Name:       s.Name.Value,
						Kind:       SymbolFunc,
						Type:       types.Bebas,
						Position:   s.Posisi(),
						IsConstant: true,
					})
				case *ast.VarDecl:
					a.currentScope.Define(&Symbol{
						Name:       s.Name.Value,
						Kind:       SymbolVar,
						Type:       types.Bebas,
						Position:   s.Posisi(),
						IsConstant: false,
					})
				case *ast.ConstDecl:
					a.currentScope.Define(&Symbol{
						Name:       s.Name.Value,
						Kind:       SymbolConst,
						Type:       types.Bebas,
						Position:   s.Posisi(),
						IsConstant: true,
					})
				}
			}
		}
	}
	a.currentScope.Define(&Symbol{
		Name:       i.Module.Value,
		Kind:       SymbolVar,
		Type:       types.Bebas,
		Position:   i.Posisi(),
		IsConstant: true,
	})
}

func (a *Analyzer) analyzeTryCatchStmt(tc *ast.TryCatchStmt) {
	if tc.TryBlock != nil {
		a.analyzeBlockStmt(tc.TryBlock)
	}

	if tc.CatchBlock != nil {
		a.enterScope()
		if tc.CatchVar != nil {
			a.currentScope.Define(&Symbol{
				Name: tc.CatchVar.Value,
				Kind: SymbolVar,
				Type: types.Teks,
			})
		}
		a.analyzeBlockStmt(tc.CatchBlock)
		a.exitScope()
	}

	if tc.FinallyBlock != nil {
		a.analyzeBlockStmt(tc.FinallyBlock)
	}
}

func (a *Analyzer) analyzeVarDecl(v *ast.VarDecl) {
	var declaredType types.Type
	if v.Type != nil {
		declaredType = a.resolveTypeAnnotation(v.Type)
	}

	var initType types.Type
	if v.Value != nil {
		initType = a.analyzeExpression(v.Value)
	}

	// Validasi kecocokan tipe deklarasi vs inisialisasi
	finalType := declaredType
	if declaredType != nil && initType != nil {
		if !initType.AssignableTo(declaredType) {
			a.reporter.AddError(v.Value.Posisi(), fmt.Sprintf(
				"Tipe tidak cocok: tidak dapat menugaskan '%s' ke variabel bertipe '%s'",
				initType.String(), declaredType.String()))
		}
	} else if declaredType == nil && initType != nil {
		// Inferensi tipe otomatis
		finalType = initType
	} else if declaredType == nil && initType == nil {
		a.reporter.AddError(v.Posisi(), "Deklarasi variabel harus menyertakan tipe data eksplisit atau nilai awal")
		finalType = types.Bebas
	}

	sym := &Symbol{
		Name:       v.Name.Value,
		Kind:       SymbolVar,
		Type:       finalType,
		Position:   v.Posisi(),
		IsConstant: false,
	}

	if !a.currentScope.Define(sym) {
		a.reporter.AddError(v.Name.Posisi(), fmt.Sprintf(
			"Pengenal '%s' sudah dideklarasikan sebelumnya dalam lingkup ini", v.Name.Value))
	}
}

func (a *Analyzer) analyzeConstDecl(c *ast.ConstDecl) {
	var declaredType types.Type
	if c.Type != nil {
		declaredType = a.resolveTypeAnnotation(c.Type)
	}

	initType := a.analyzeExpression(c.Value)
	finalType := declaredType

	if declaredType != nil && initType != nil {
		if !initType.AssignableTo(declaredType) {
			a.reporter.AddError(c.Value.Posisi(), fmt.Sprintf(
				"Tipe tidak cocok: tidak dapat menugaskan konstanta '%s' ke tipe '%s'",
				initType.String(), declaredType.String()))
		}
	} else if initType != nil {
		finalType = initType
	}

	sym := &Symbol{
		Name:       c.Name.Value,
		Kind:       SymbolConst,
		Type:       finalType,
		Position:   c.Posisi(),
		IsConstant: true,
	}

	if !a.currentScope.Define(sym) {
		a.reporter.AddError(c.Name.Posisi(), fmt.Sprintf(
			"Konstanta '%s' sudah dideklarasikan dalam lingkup ini", c.Name.Value))
	}
}

func (a *Analyzer) analyzeFunctionDecl(f *ast.FunctionDecl) {
	paramTypes := make([]types.Type, len(f.Parameters))
	for i, p := range f.Parameters {
		if p.Type != nil {
			paramTypes[i] = a.resolveTypeAnnotation(p.Type)
		} else {
			paramTypes[i] = types.Bebas
		}
	}

	var returnType types.Type = types.Bebas
	if f.ReturnType != nil {
		returnType = a.resolveTypeAnnotation(f.ReturnType)
	}

	fnType := &types.FungsiType{
		Params:     paramTypes,
		ReturnType: returnType,
	}

	fnSym := &Symbol{
		Name:       f.Name.Value,
		Kind:       SymbolFunc,
		Type:       fnType,
		Position:   f.Posisi(),
		IsConstant: true,
	}

	// Daftarkan fungsi ke cakupan saat ini agar dapat dipanggil rekursif
	if !a.currentScope.Define(fnSym) {
		a.reporter.AddError(f.Name.Posisi(), fmt.Sprintf(
			"Fungsi '%s' sudah dideklarasikan dalam lingkup ini", f.Name.Value))
	}

	// Masuk ke cakupan fungsi baru
	a.enterScope()
	oldFunc := a.currentFunc
	a.currentFunc = fnType

	for i, p := range f.Parameters {
		pSym := &Symbol{
			Name:       p.Name.Value,
			Kind:       SymbolParam,
			Type:       paramTypes[i],
			Position:   p.Posisi(),
			IsConstant: false,
		}
		if !a.currentScope.Define(pSym) {
			a.reporter.AddError(p.Posisi(), fmt.Sprintf("Parameter '%s' didefinisikan ganda", p.Name.Value))
		}
	}

	for _, stmt := range f.Body.Statements {
		a.analyzeStatement(stmt)
	}

	a.currentFunc = oldFunc
	a.exitScope()
}

func (a *Analyzer) analyzeFunctionLiteral(fl *ast.FunctionLiteral) types.Type {
	var paramTypes []types.Type
	for _, p := range fl.Parameters {
		var pt types.Type = types.Bebas
		if p.Type != nil {
			pt = a.resolveTypeAnnotation(p.Type)
		}
		paramTypes = append(paramTypes, pt)
	}

	var retType types.Type = types.Bebas
	if fl.ReturnType != nil {
		retType = a.resolveTypeAnnotation(fl.ReturnType)
	}
	fnType := &types.FungsiType{
		Params:     paramTypes,
		ReturnType: retType,
	}

	a.enterScope()
	oldFunc := a.currentFunc
	a.currentFunc = fnType

	for i, p := range fl.Parameters {
		pSym := &Symbol{
			Name:       p.Name.Value,
			Kind:       SymbolParam,
			Type:       paramTypes[i],
			Position:   p.Posisi(),
			IsConstant: false,
		}
		a.currentScope.Define(pSym)
	}

	if fl.Body != nil {
		for _, stmt := range fl.Body.Statements {
			a.analyzeStatement(stmt)
		}
	}

	a.currentFunc = oldFunc
	a.exitScope()
	return fnType
}

func (a *Analyzer) analyzeIfStmt(i *ast.IfStmt) {
	condType := a.analyzeExpression(i.Condition)
	if condType != nil && !condType.Equals(types.Logika) {
		a.reporter.AddError(i.Condition.Posisi(), fmt.Sprintf(
			"Kondisi 'jika' harus bertipe 'Logika', didapat '%s'", condType.String()))
	}

	a.analyzeBlockStmt(i.Consequence)

	for _, ei := range i.ElseIfs {
		eiCond := a.analyzeExpression(ei.Condition)
		if eiCond != nil && !eiCond.Equals(types.Logika) {
			a.reporter.AddError(ei.Condition.Posisi(), fmt.Sprintf(
				"Kondisi 'atau_jika' harus bertipe 'Logika', didapat '%s'", eiCond.String()))
		}
		a.analyzeBlockStmt(ei.Conseq)
	}

	if i.Alternative != nil {
		a.analyzeBlockStmt(i.Alternative)
	}
}

func (a *Analyzer) analyzeWhileStmt(w *ast.WhileStmt) {
	condType := a.analyzeExpression(w.Condition)
	if condType != nil && !condType.Equals(types.Logika) {
		a.reporter.AddError(w.Condition.Posisi(), fmt.Sprintf(
			"Kondisi 'selama' harus bertipe 'Logika', didapat '%s'", condType.String()))
	}

	a.loopDepth++
	a.analyzeBlockStmt(w.Body)
	a.loopDepth--
}

func (a *Analyzer) analyzeForStmt(f *ast.ForStmt) {
	iterType := a.analyzeExpression(f.Iterable)

	var elemType types.Type = types.Bilangan
	if rangeType, ok := iterType.(*types.DaftarType); ok {
		elemType = rangeType.Elem
	} else if iterType != nil && !iterType.Equals(types.Bilangan) {
		a.reporter.AddError(f.Iterable.Posisi(), fmt.Sprintf(
			"Objek perulangan 'untuk' harus berupa rentang atau Daftar, didapat '%s'", iterType.String()))
	}

	a.enterScope()
	a.currentScope.Define(&Symbol{
		Name:       f.Variable.Value,
		Kind:       SymbolVar,
		Type:       elemType,
		Position:   f.Variable.Posisi(),
		IsConstant: false,
	})

	a.loopDepth++
	for _, stmt := range f.Body.Statements {
		a.analyzeStatement(stmt)
	}
	a.loopDepth--

	a.exitScope()
}

func (a *Analyzer) analyzeReturnStmt(r *ast.ReturnStmt) {
	if a.currentFunc == nil {
		a.reporter.AddError(r.Posisi(), "Pernyataan 'kembalikan' hanya boleh berada di dalam fungsi")
		return
	}

	var retType types.Type = types.Kosong
	if r.Value != nil {
		retType = a.analyzeExpression(r.Value)
	}

	if !retType.AssignableTo(a.currentFunc.ReturnType) {
		a.reporter.AddError(r.Posisi(), fmt.Sprintf(
			"Tipe nilai kembalian '%s' tidak cocok dengan deklarasi fungsi '%s'",
			retType.String(), a.currentFunc.ReturnType.String()))
	}
}

func (a *Analyzer) analyzeBreakStmt(b *ast.BreakStmt) {
	if a.loopDepth <= 0 {
		a.reporter.AddError(b.Posisi(), "Pernyataan 'berhenti' hanya boleh berada di dalam perulangan")
	}
}

func (a *Analyzer) analyzeContinueStmt(c *ast.ContinueStmt) {
	if a.loopDepth <= 0 {
		a.reporter.AddError(c.Posisi(), "Pernyataan 'lanjutkan' hanya boleh berada di dalam perulangan")
	}
}

func (a *Analyzer) analyzePrintStmt(p *ast.PrintStmt) {
	for _, arg := range p.Arguments {
		a.analyzeExpression(arg)
	}
}

func (a *Analyzer) analyzeBlockStmt(b *ast.BlockStmt) {
	a.enterScope()
	for _, stmt := range b.Statements {
		a.analyzeStatement(stmt)
	}
	a.exitScope()
}

// analyzeExpression menganalisis ekspresi dan menyimpulkan tipenya.
func (a *Analyzer) analyzeExpression(expr ast.Expression) types.Type {
	if expr == nil {
		return types.Kosong
	}

	var t types.Type

	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		t = types.Bilangan
	case *ast.FloatLiteral:
		t = types.Desimal
	case *ast.StringLiteral:
		t = types.Teks
	case *ast.CharLiteral:
		t = types.Karakter
	case *ast.BooleanLiteral:
		t = types.Logika
	case *ast.NullLiteral:
		t = types.Kosong
	case *ast.Identifier:
		sym, _ := a.currentScope.Lookup(e.Value)
		if sym == nil {
			msg := fmt.Sprintf("Pengenal '%s' belum dideklarasikan", e.Value)
			if sug := diagnostics.SuggestKeyword(e.Value); sug != "" {
				a.reporter.AddErrorWithSuggestion(e.Posisi(), msg, sug)
			} else {
				a.reporter.AddError(e.Posisi(), msg)
			}
			t = types.Bebas
		} else {
			t = sym.Type
		}
	case *ast.UnaryExpr:
		rightType := a.analyzeExpression(e.Right)
		if e.Operator == "!" {
			if rightType != nil && !rightType.Equals(types.Logika) {
				a.reporter.AddError(e.Posisi(), fmt.Sprintf("Operator '!' mengharapkan Logika, didapat '%s'", rightType.String()))
			}
			t = types.Logika
		} else if e.Operator == "-" || e.Operator == "+" {
			if rightType != nil && !rightType.Equals(types.Bilangan) && !rightType.Equals(types.Desimal) {
				a.reporter.AddError(e.Posisi(), fmt.Sprintf("Operator uner '%s' mengharapkan Bilangan atau Desimal", e.Operator))
			}
			t = rightType
		}
	case *ast.BinaryExpr:
		t = a.analyzeBinaryExpr(e)
	case *ast.AssignExpr:
		t = a.analyzeAssignExpr(e)
	case *ast.RangeExpr:
		startT := a.analyzeExpression(e.Start)
		endT := a.analyzeExpression(e.End)
		if startT != nil && !startT.Equals(types.Bilangan) {
			a.reporter.AddError(e.Start.Posisi(), "Awal rentang harus bertipe Bilangan")
		}
		if endT != nil && !endT.Equals(types.Bilangan) {
			a.reporter.AddError(e.End.Posisi(), "Akhir rentang harus bertipe Bilangan")
		}
		t = &types.DaftarType{Elem: types.Bilangan}
	case *ast.ArrayLiteral:
		t = a.analyzeArrayLiteral(e)
	case *ast.MapLiteral:
		t = a.analyzeMapLiteral(e)
	case *ast.FunctionLiteral:
		t = a.analyzeFunctionLiteral(e)
	case *ast.CallExpr:
		t = a.analyzeCallExpr(e)
	case *ast.IndexExpr:
		t = a.analyzeIndexExpr(e)
	case *ast.MemberExpr:
		t = a.analyzeMemberExpr(e)
	default:
		t = types.Bebas
	}

	a.exprTypes[expr] = t
	return t
}

func (a *Analyzer) analyzeMemberExpr(m *ast.MemberExpr) types.Type {
	a.analyzeExpression(m.Object)
	return types.Bebas
}

func (a *Analyzer) analyzeBinaryExpr(b *ast.BinaryExpr) types.Type {
	leftT := a.analyzeExpression(b.Left)
	rightT := a.analyzeExpression(b.Right)

	if leftT == nil || rightT == nil {
		return types.Bebas
	}

	switch b.Operator {
	case "+":
		// Dukungan konkatenasi teks: Teks + apa saja atau apa saja + Teks
		if leftT.Equals(types.Teks) || rightT.Equals(types.Teks) {
			return types.Teks
		}
		if leftT.Equals(types.Bilangan) && rightT.Equals(types.Bilangan) {
			return types.Bilangan
		}
		if leftT.Equals(types.Desimal) && rightT.Equals(types.Desimal) {
			return types.Desimal
		}
		a.reporter.AddError(b.Posisi(), fmt.Sprintf(
			"Operator '+' tidak dapat diterapkan antara '%s' dan '%s'", leftT.String(), rightT.String()))
		return types.Bebas

	case "-", "*", "/":
		if leftT.Equals(types.Bilangan) && rightT.Equals(types.Bilangan) {
			return types.Bilangan
		}
		if leftT.Equals(types.Desimal) && rightT.Equals(types.Desimal) {
			return types.Desimal
		}
		a.reporter.AddError(b.Posisi(), fmt.Sprintf(
			"Operator '%s' mengharapkan pasangan numerik yang sama (Bilangan atau Desimal), didapat '%s' dan '%s'",
			b.Operator, leftT.String(), rightT.String()))
		return types.Bebas

	case "%":
		if leftT.Equals(types.Bilangan) && rightT.Equals(types.Bilangan) {
			return types.Bilangan
		}
		a.reporter.AddError(b.Posisi(), fmt.Sprintf(
			"Operator '%%' (modulo) hanya berlaku untuk Bilangan, didapat '%s' dan '%s'",
			leftT.String(), rightT.String()))
		return types.Bilangan

	case "<", "<=", ">", ">=":
		if (leftT.Equals(types.Bilangan) && rightT.Equals(types.Bilangan)) ||
			(leftT.Equals(types.Desimal) && rightT.Equals(types.Desimal)) {
			return types.Logika
		}
		a.reporter.AddError(b.Posisi(), fmt.Sprintf(
			"Pembanding relasional '%s' hanya berlaku untuk angka numerik setara", b.Operator))
		return types.Logika

	case "==", "!=":
		if !leftT.Equals(rightT) && !leftT.AssignableTo(rightT) && !rightT.AssignableTo(leftT) {
			a.reporter.AddWarning(b.Posisi(), fmt.Sprintf(
				"Pembandingan '%s' antara tipe yang berbeda ('%s' dan '%s') akan selalu bernilai konstan",
				b.Operator, leftT.String(), rightT.String()))
		}
		return types.Logika

	case "&&", "||":
		if !leftT.Equals(types.Logika) || !rightT.Equals(types.Logika) {
			a.reporter.AddError(b.Posisi(), fmt.Sprintf(
				"Operator logika '%s' mengharapkan kedua sisi bertipe Logika", b.Operator))
		}
		return types.Logika

	default:
		return types.Bebas
	}
}

func (a *Analyzer) analyzeAssignExpr(ae *ast.AssignExpr) types.Type {
	switch left := ae.Left.(type) {
	case *ast.Identifier:
		sym, _ := a.currentScope.Lookup(left.Value)
		if sym == nil {
			a.reporter.AddError(left.Posisi(), fmt.Sprintf("Variabel '%s' belum dideklarasikan", left.Value))
			return types.Bebas
		}

		if sym.IsConstant {
			a.reporter.AddError(left.Posisi(), fmt.Sprintf(
				"Konstanta '%s' tidak dapat diubah nilainya", left.Value))
		}

		valType := a.analyzeExpression(ae.Value)
		if valType != nil && !valType.AssignableTo(sym.Type) {
			a.reporter.AddError(ae.Posisi(), fmt.Sprintf(
				"Tidak dapat menugaskan tipe '%s' ke variabel '%s' yang bertipe '%s'",
				valType.String(), sym.Name, sym.Type.String()))
		}
		return sym.Type

	case *ast.MemberExpr:
		a.analyzeExpression(left.Object)
		return a.analyzeExpression(ae.Value)

	case *ast.IndexExpr:
		a.analyzeExpression(left.Left)
		a.analyzeExpression(left.Index)
		return a.analyzeExpression(ae.Value)

	default:
		a.reporter.AddError(ae.Left.Posisi(), "Target penugasan harus berupa nama variabel, properti, atau indeks")
		return types.Bebas
	}
}

func (a *Analyzer) analyzeCallExpr(ce *ast.CallExpr) types.Type {
	// Pemanggilan khusus fungsi bawaan tampilkan dan tegaskan
	if ident, isIdent := ce.Function.(*ast.Identifier); isIdent && (ident.Value == "tampilkan" || ident.Value == "tegaskan") {
		for _, arg := range ce.Arguments {
			a.analyzeExpression(arg)
		}
		return types.Kosong
	}

	fnType := a.analyzeExpression(ce.Function)
	if fnType == types.Bebas {
		for _, arg := range ce.Arguments {
			a.analyzeExpression(arg)
		}
		return types.Bebas
	}

	ft, ok := fnType.(*types.FungsiType)
	if !ok {
		a.reporter.AddError(ce.Function.Posisi(), fmt.Sprintf("Ekspresi bertipe '%s' tidak dapat dipanggil sebagai fungsi", fnType.String()))
		return types.Bebas
	}

	if len(ce.Arguments) != len(ft.Params) {
		a.reporter.AddError(ce.Posisi(), fmt.Sprintf(
			"Jumlah argumen salah: fungsi mengharapkan %d argumen, tetapi diberikan %d",
			len(ft.Params), len(ce.Arguments)))
	} else {
		for i, arg := range ce.Arguments {
			argT := a.analyzeExpression(arg)
			if argT != nil && !argT.AssignableTo(ft.Params[i]) {
				a.reporter.AddError(arg.Posisi(), fmt.Sprintf(
					"Argumen ke-%d tidak cocok: diharapkan '%s', didapat '%s'",
					i+1, ft.Params[i].String(), argT.String()))
			}
		}
	}

	return ft.ReturnType
}

func (a *Analyzer) analyzeIndexExpr(ie *ast.IndexExpr) types.Type {
	leftT := a.analyzeExpression(ie.Left)
	idxT := a.analyzeExpression(ie.Index)

	if leftT == nil || leftT == types.Bebas {
		return types.Bebas
	}

	if dt, ok := leftT.(*types.DaftarType); ok {
		if idxT != nil && !idxT.Equals(types.Bilangan) {
			a.reporter.AddError(ie.Index.Posisi(), fmt.Sprintf("Indeks Daftar harus berupa Bilangan, didapat '%s'", idxT.String()))
		}
		return dt.Elem
	}

	if pt, ok := leftT.(*types.PetaType); ok {
		if idxT != nil && !idxT.AssignableTo(pt.Key) {
			a.reporter.AddError(ie.Index.Posisi(), fmt.Sprintf("Kunci Peta harus berupa '%s', didapat '%s'", pt.Key.String(), idxT.String()))
		}
		return pt.Value
	}

	if leftT == types.Teks {
		if idxT != nil && !idxT.Equals(types.Bilangan) {
			a.reporter.AddError(ie.Index.Posisi(), "Indeks Teks harus berupa Bilangan")
		}
		return types.Karakter
	}

	a.reporter.AddError(ie.Left.Posisi(), fmt.Sprintf("Tipe '%s' tidak dapat diindeks", leftT.String()))
	return types.Bebas
}

func (a *Analyzer) analyzeArrayLiteral(al *ast.ArrayLiteral) types.Type {
	if len(al.Elements) == 0 {
		return &types.DaftarType{Elem: types.Bebas}
	}

	firstT := a.analyzeExpression(al.Elements[0])
	for i := 1; i < len(al.Elements); i++ {
		elemT := a.analyzeExpression(al.Elements[i])
		if elemT != nil && firstT != nil && !elemT.AssignableTo(firstT) {
			a.reporter.AddError(al.Elements[i].Posisi(), fmt.Sprintf(
				"Elemen ke-%d bertipe '%s' tidak cocok dengan tipe daftar '%s'",
				i+1, elemT.String(), firstT.String()))
		}
	}

	return &types.DaftarType{Elem: firstT}
}

func (a *Analyzer) analyzeMapLiteral(ml *ast.MapLiteral) types.Type {
	if len(ml.Pairs) == 0 {
		return &types.PetaType{Key: types.Bebas, Value: types.Bebas}
	}

	var firstKeyT, firstValT types.Type
	for i, pair := range ml.Pairs {
		kt := a.analyzeExpression(pair.Key)
		vt := a.analyzeExpression(pair.Value)
		if i == 0 {
			firstKeyT = kt
			firstValT = vt
		}
	}

	if firstKeyT == nil {
		firstKeyT = types.Bebas
	}
	if firstValT == nil {
		firstValT = types.Bebas
	}

	return &types.PetaType{Key: firstKeyT, Value: firstValT}
}

func (a *Analyzer) resolveTypeAnnotation(annot *ast.TypeAnnotation) types.Type {
	if annot == nil {
		return types.Kosong
	}

	if annot.Name == "Daftar" {
		var elemT types.Type = types.Bebas
		if len(annot.Generics) == 1 {
			elemT = a.resolveTypeAnnotation(annot.Generics[0])
		}
		res := &types.DaftarType{Elem: elemT}
		if annot.Nullable {
			return &types.OpsionalType{Inner: res}
		}
		return res
	}

	if annot.Name == "Peta" {
		var keyT, valT types.Type = types.Bebas, types.Bebas
		if len(annot.Generics) == 2 {
			keyT = a.resolveTypeAnnotation(annot.Generics[0])
			valT = a.resolveTypeAnnotation(annot.Generics[1])
		}
		res := &types.PetaType{Key: keyT, Value: valT}
		if annot.Nullable {
			return &types.OpsionalType{Inner: res}
		}
		return res
	}

	t := types.FromName(annot.Name)
	if t == nil {
		a.reporter.AddError(annot.Posisi(), fmt.Sprintf("Tipe data '%s' tidak dikenal", annot.Name))
		return types.Bebas
	}

	if annot.Nullable {
		return &types.OpsionalType{Inner: t}
	}

	return t
}
