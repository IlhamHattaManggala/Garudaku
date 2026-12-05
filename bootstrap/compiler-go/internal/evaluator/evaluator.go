package evaluator

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/stdlib"
)

// Evaluator mengeksekusi pohon sintaksis program Garudaku.
type Evaluator struct {
	out         io.Writer
	AssertCount int
	LastError   *KesalahanVal
}

// NewEvaluator membuat instance evaluator baru.
func NewEvaluator(out io.Writer) *Evaluator {
	if out == nil {
		out = os.Stdout
	}
	return &Evaluator{out: out}
}

// Eval mengevaluasi node AST apa pun dalam konteks environment tertentu.
func (ev *Evaluator) Eval(node ast.Node, env *Environment) Value {
	if node == nil {
		return KosongInstance
	}

	switch n := node.(type) {
	case *ast.Program:
		return ev.evalProgram(n, env)

	case *ast.BlockStmt:
		return ev.evalBlockStatement(n, env)

	case *ast.VarDecl:
		return ev.evalVarDecl(n, env)

	case *ast.ConstDecl:
		return ev.evalConstDecl(n, env)

	case *ast.FunctionDecl:
		return ev.evalFunctionDecl(n, env)

	case *ast.ClassDecl:
		return ev.evalClassDecl(n, env)

	case *ast.IfStmt:
		return ev.evalIfStmt(n, env)

	case *ast.WhileStmt:
		return ev.evalWhileStmt(n, env)

	case *ast.ForStmt:
		return ev.evalForStmt(n, env)

	case *ast.ReturnStmt:
		var val Value = KosongInstance
		if n.Value != nil {
			val = ev.Eval(n.Value, env)
		}
		return &ReturnValue{Value: val}

	case *ast.BreakStmt:
		return &BreakSignal{}

	case *ast.ContinueStmt:
		return &ContinueSignal{}

	case *ast.PrintStmt:
		return ev.evalPrintStmt(n, env)

	case *ast.ImportDecl:
		return ev.evalImportDecl(n, env)

	case *ast.TryCatchStmt:
		return ev.evalTryCatchStmt(n, env)

	case *ast.ThrowStmt:
		val := ev.Eval(n.Value, env)
		return &KesalahanVal{Message: val.String()}

	case *ast.GoStmt:
		go func(call ast.Expression, localEnv *Environment) {
			ev.Eval(call, localEnv)
		}(n.Call, NewEnclosedEnvironment(env))
		return KosongInstance

	case *ast.TundaStmt:
		env.AddDefer(n.Call)
		return KosongInstance

	case *ast.PilihanDecl:
		entries := make(map[string]Value)
		for _, variant := range n.Variants {
			vName := variant.Value
			entries[vName] = &TeksVal{Val: vName}
			env.Define(vName, entries[vName])
		}
		enumObj := &PetaVal{Entries: entries}
		env.Define(n.Name.Value, enumObj)
		return KosongInstance

	case *ast.CocokkanStmt:
		return ev.evalCocokkan(n, env)

	case *ast.DestructureArrayStmt:
		val := ev.Eval(n.Value, env)
		var elements []Value
		if d, ok := val.(*DaftarVal); ok {
			elements = d.Elements
		}
		for i, nameIdent := range n.Names {
			var elemVal Value = KosongInstance
			if i < len(elements) {
				elemVal = elements[i]
			}
			env.Define(nameIdent.Value, elemVal)
		}
		return KosongInstance

	case *ast.DestructureMapStmt:
		val := ev.Eval(n.Value, env)
		var entries map[string]Value
		if p, ok := val.(*PetaVal); ok {
			entries = p.Entries
		} else if o, ok := val.(*ObjekVal); ok {
			entries = o.Fields
		}
		for _, nameIdent := range n.Names {
			var fieldVal Value = KosongInstance
			if entries != nil {
				if v, found := entries[nameIdent.Value]; found {
					fieldVal = v
				}
			}
			env.Define(nameIdent.Value, fieldVal)
		}
		return KosongInstance

	case *ast.ExprStmt:
		return ev.Eval(n.Expression, env)

	// Literal & Ekspresi Dasar
	case *ast.IntegerLiteral:
		return &BilanganVal{Val: n.Value}

	case *ast.FloatLiteral:
		return &DesimalVal{Val: n.Value}

	case *ast.StringLiteral:
		return &TeksVal{Val: n.Value}

	case *ast.CharLiteral:
		return &KarakterVal{Val: n.Value}

	case *ast.BooleanLiteral:
		if n.Value {
			return BenarInstance
		}
		return SalahInstance

	case *ast.NullLiteral:
		return KosongInstance

	case *ast.ArrayLiteral:
		elements := make([]Value, len(n.Elements))
		for i, el := range n.Elements {
			elements[i] = ev.Eval(el, env)
		}
		return &DaftarVal{Elements: elements}

	case *ast.MapLiteral:
		entries := make(map[string]Value)
		for _, pair := range n.Pairs {
			kVal := ev.Eval(pair.Key, env)
			vVal := ev.Eval(pair.Value, env)
			entries[kVal.String()] = vVal
		}
		return &PetaVal{Entries: entries}

	case *ast.FunctionLiteral:
		return &FungsiVal{
			Parameters: n.Parameters,
			Body:       n.Body,
			Env:        env,
		}

	case *ast.Identifier:
		if val, ok := env.Get(n.Value); ok {
			return val
		}
		return KosongInstance

	case *ast.UnaryExpr:
		right := ev.Eval(n.Right, env)
		return ev.evalUnary(n.Operator, right)

	case *ast.BinaryExpr:
		if n.Operator == "??" {
			left := ev.Eval(n.Left, env)
			if left != nil && left.Type() != "Kosong" {
				return left
			}
			return ev.Eval(n.Right, env)
		}
		left := ev.Eval(n.Left, env)
		right := ev.Eval(n.Right, env)
		return ev.evalBinary(n.Operator, left, right)

	case *ast.AssignExpr:
		return ev.evalAssign(n, env)

	case *ast.RangeExpr:
		start := ev.Eval(n.Start, env)
		end := ev.Eval(n.End, env)
		return ev.evalRange(start, end)

	case *ast.CallExpr:
		return ev.evalCall(n, env)

	case *ast.IndexExpr:
		left := ev.Eval(n.Left, env)
		idx := ev.Eval(n.Index, env)
		return ev.evalIndex(left, idx)

	case *ast.MemberExpr:
		return ev.evalMemberExpr(n, env)
	}

	return KosongInstance
}

func (ev *Evaluator) evalProgram(p *ast.Program, env *Environment) Value {
	defer ev.runDefers(env)
	var result Value = KosongInstance
	for _, stmt := range p.Pernyataan {
		result = ev.Eval(stmt, env)
		if ret, ok := result.(*ReturnValue); ok {
			return ret.Value
		}
		if err, ok := result.(*KesalahanVal); ok {
			fmt.Fprintf(ev.out, "Kesalahan Tak Tertangani: %s\n", err.Message)
			return err
		}
	}
	return result
}

func (ev *Evaluator) evalBlockStatement(b *ast.BlockStmt, env *Environment) Value {
	var result Value = KosongInstance
	for _, stmt := range b.Statements {
		result = ev.Eval(stmt, env)
		if result != nil {
			rt := result.Type()
			if rt == "ReturnValue" || rt == "Break" || rt == "Continue" || rt == "Kesalahan" {
				return result
			}
		}
	}
	return result
}

func (ev *Evaluator) evalTryCatchStmt(tc *ast.TryCatchStmt, env *Environment) Value {
	var result Value = KosongInstance
	var errVal *KesalahanVal

	func() {
		defer func() {
			if r := recover(); r != nil {
				errVal = &KesalahanVal{Message: fmt.Sprint(r)}
			}
		}()
		res := ev.Eval(tc.TryBlock, env)
		if k, ok := res.(*KesalahanVal); ok {
			errVal = k
		} else {
			result = res
		}
	}()

	if errVal != nil && tc.CatchBlock != nil {
		catchEnv := NewEnclosedEnvironment(env)
		if tc.CatchVar != nil {
			catchEnv.Define(tc.CatchVar.Value, &TeksVal{Val: errVal.Message})
		}
		result = ev.Eval(tc.CatchBlock, catchEnv)
	}

	if tc.FinallyBlock != nil {
		finallyRes := ev.Eval(tc.FinallyBlock, env)
		if finallyRes != nil && (finallyRes.Type() == "ReturnValue" || finallyRes.Type() == "Kesalahan") {
			result = finallyRes
		}
	}

	return result
}

func (ev *Evaluator) evalVarDecl(v *ast.VarDecl, env *Environment) Value {
	var val Value = KosongInstance
	if v.Value != nil {
		val = ev.Eval(v.Value, env)
	}
	env.Define(v.Name.Value, val)
	return val
}

func (ev *Evaluator) evalConstDecl(c *ast.ConstDecl, env *Environment) Value {
	val := ev.Eval(c.Value, env)
	env.Define(c.Name.Value, val)
	return val
}

func (ev *Evaluator) evalFunctionDecl(f *ast.FunctionDecl, env *Environment) Value {
	fn := &FungsiVal{
		Name:       f.Name.Value,
		Parameters: f.Parameters,
		Body:       f.Body,
		Env:        env,
	}
	env.Define(f.Name.Value, fn)
	return fn
}

func (ev *Evaluator) evalClassDecl(c *ast.ClassDecl, env *Environment) Value {
	cls := &KelasVal{
		Name:        c.Name.Value,
		Constructor: c.Constructor,
		Methods:     make(map[string]*ast.FunctionDecl),
		Env:         env,
	}
	for _, m := range c.Methods {
		cls.Methods[m.Name.Value] = m
	}
	env.Define(c.Name.Value, cls)
	return cls
}

func (ev *Evaluator) evalIfStmt(i *ast.IfStmt, env *Environment) Value {
	cond := ev.Eval(i.Condition, env)
	if isTruthy(cond) {
		enclosed := NewEnclosedEnvironment(env)
		return ev.evalBlockStatement(i.Consequence, enclosed)
	}

	for _, ei := range i.ElseIfs {
		eiCond := ev.Eval(ei.Condition, env)
		if isTruthy(eiCond) {
			enclosed := NewEnclosedEnvironment(env)
			return ev.evalBlockStatement(ei.Conseq, enclosed)
		}
	}

	if i.Alternative != nil {
		enclosed := NewEnclosedEnvironment(env)
		return ev.evalBlockStatement(i.Alternative, enclosed)
	}

	return KosongInstance
}

func (ev *Evaluator) evalWhileStmt(w *ast.WhileStmt, env *Environment) Value {
	for isTruthy(ev.Eval(w.Condition, env)) {
		enclosed := NewEnclosedEnvironment(env)
		res := ev.evalBlockStatement(w.Body, enclosed)
		if res != nil {
			if res.Type() == "Break" {
				break
			}
			if res.Type() == "ReturnValue" {
				return res
			}
		}
	}
	return KosongInstance
}

func (ev *Evaluator) evalForStmt(f *ast.ForStmt, env *Environment) Value {
	iterVal := ev.Eval(f.Iterable, env)
	list, ok := iterVal.(*DaftarVal)
	if !ok {
		return KosongInstance
	}

	for _, item := range list.Elements {
		enclosed := NewEnclosedEnvironment(env)
		enclosed.Define(f.Variable.Value, item)
		res := ev.evalBlockStatement(f.Body, enclosed)
		if res != nil {
			if res.Type() == "Break" {
				break
			}
			if res.Type() == "ReturnValue" {
				return res
			}
		}
	}

	return KosongInstance
}

func (ev *Evaluator) evalPrintStmt(p *ast.PrintStmt, env *Environment) Value {
	var parts []string
	for _, arg := range p.Arguments {
		val := ev.Eval(arg, env)
		parts = append(parts, val.String())
	}
	fmt.Fprintln(ev.out, strings.Join(parts, " "))
	return KosongInstance
}

func (ev *Evaluator) evalUnary(op string, right Value) Value {
	switch op {
	case "!":
		if isTruthy(right) {
			return SalahInstance
		}
		return BenarInstance
	case "-":
		if num, ok := right.(*BilanganVal); ok {
			return &BilanganVal{Val: -num.Val}
		}
		if dec, ok := right.(*DesimalVal); ok {
			return &DesimalVal{Val: -dec.Val}
		}
	case "+":
		return right
	}
	return KosongInstance
}

func (ev *Evaluator) evalBinary(op string, left, right Value) Value {
	// Konkatenasi teks jika salah satu sisi adalah Teks
	if op == "+" {
		if _, isLeftTxt := left.(*TeksVal); isLeftTxt {
			return &TeksVal{Val: left.String() + right.String()}
		}
		if _, isRightTxt := right.(*TeksVal); isRightTxt {
			return &TeksVal{Val: left.String() + right.String()}
		}
	}

	// Operasi Bilangan bulat
	if lNum, ok1 := left.(*BilanganVal); ok1 {
		if rNum, ok2 := right.(*BilanganVal); ok2 {
			switch op {
			case "+":
				return &BilanganVal{Val: lNum.Val + rNum.Val}
			case "-":
				return &BilanganVal{Val: lNum.Val - rNum.Val}
			case "*":
				return &BilanganVal{Val: lNum.Val * rNum.Val}
			case "/":
				if rNum.Val == 0 {
					return &BilanganVal{Val: 0}
				}
				return &BilanganVal{Val: lNum.Val / rNum.Val}
			case "%":
				if rNum.Val == 0 {
					return &BilanganVal{Val: 0}
				}
				return &BilanganVal{Val: lNum.Val % rNum.Val}
			case "==":
				return boolToLogika(lNum.Val == rNum.Val)
			case "!=":
				return boolToLogika(lNum.Val != rNum.Val)
			case "<":
				return boolToLogika(lNum.Val < rNum.Val)
			case "<=":
				return boolToLogika(lNum.Val <= rNum.Val)
			case ">":
				return boolToLogika(lNum.Val > rNum.Val)
			case ">=":
				return boolToLogika(lNum.Val >= rNum.Val)
			}
		}
	}

	// Operasi Desimal pecahan
	if lDec, ok1 := left.(*DesimalVal); ok1 {
		if rDec, ok2 := right.(*DesimalVal); ok2 {
			switch op {
			case "+":
				return &DesimalVal{Val: lDec.Val + rDec.Val}
			case "-":
				return &DesimalVal{Val: lDec.Val - rDec.Val}
			case "*":
				return &DesimalVal{Val: lDec.Val * rDec.Val}
			case "/":
				return &DesimalVal{Val: lDec.Val / rDec.Val}
			case "==":
				return boolToLogika(lDec.Val == rDec.Val)
			case "!=":
				return boolToLogika(lDec.Val != rDec.Val)
			case "<":
				return boolToLogika(lDec.Val < rDec.Val)
			case "<=":
				return boolToLogika(lDec.Val <= rDec.Val)
			case ">":
				return boolToLogika(lDec.Val > rDec.Val)
			case ">=":
				return boolToLogika(lDec.Val >= rDec.Val)
			}
		}
	}

	// Operasi Campuran Bilangan Bulat dan Desimal Pecahan
	var lFloat, rFloat float64
	isMixed := false
	if lNum, ok := left.(*BilanganVal); ok {
		if rDec, ok2 := right.(*DesimalVal); ok2 {
			lFloat = float64(lNum.Val)
			rFloat = rDec.Val
			isMixed = true
		}
	} else if lDec, ok := left.(*DesimalVal); ok {
		if rNum, ok2 := right.(*BilanganVal); ok2 {
			lFloat = lDec.Val
			rFloat = float64(rNum.Val)
			isMixed = true
		}
	}
	if isMixed {
		switch op {
		case "+":
			return &DesimalVal{Val: lFloat + rFloat}
		case "-":
			return &DesimalVal{Val: lFloat - rFloat}
		case "*":
			return &DesimalVal{Val: lFloat * rFloat}
		case "/":
			if rFloat == 0 {
				return &DesimalVal{Val: 0}
			}
			return &DesimalVal{Val: lFloat / rFloat}
		case "==":
			return boolToLogika(lFloat == rFloat)
		case "!=":
			return boolToLogika(lFloat != rFloat)
		case "<":
			return boolToLogika(lFloat < rFloat)
		case "<=":
			return boolToLogika(lFloat <= rFloat)
		case ">":
			return boolToLogika(lFloat > rFloat)
		case ">=":
			return boolToLogika(lFloat >= rFloat)
		}
	}

	// Operasi Logika
	if op == "&&" {
		return boolToLogika(isTruthy(left) && isTruthy(right))
	}
	if op == "||" {
		return boolToLogika(isTruthy(left) || isTruthy(right))
	}
	if op == "==" {
		return boolToLogika(left.String() == right.String())
	}
	if op == "!=" {
		return boolToLogika(left.String() != right.String())
	}

	// Perbandingan Teks lexicographical
	if lTxt, ok1 := left.(*TeksVal); ok1 {
		if rTxt, ok2 := right.(*TeksVal); ok2 {
			switch op {
			case "<":
				return boolToLogika(lTxt.Val < rTxt.Val)
			case "<=":
				return boolToLogika(lTxt.Val <= rTxt.Val)
			case ">":
				return boolToLogika(lTxt.Val > rTxt.Val)
			case ">=":
				return boolToLogika(lTxt.Val >= rTxt.Val)
			}
		}
	}

	return KosongInstance
}

func (ev *Evaluator) evalAssign(ae *ast.AssignExpr, env *Environment) Value {
	val := ev.Eval(ae.Value, env)

	switch target := ae.Left.(type) {
	case *ast.Identifier:
		if ae.Operator == "=" {
			env.Set(target.Value, val)
			return val
		}
		curVal, exists := env.Get(target.Value)
		if !exists {
			return KosongInstance
		}
		baseOp := string(ae.Operator[0])
		newVal := ev.evalBinary(baseOp, curVal, val)
		env.Set(target.Value, newVal)
		return newVal

	case *ast.MemberExpr:
		obj := ev.Eval(target.Object, env)
		if o, ok := obj.(*ObjekVal); ok {
			if ae.Operator == "=" {
				o.Fields[target.Property] = val
				return val
			}
			curVal, exists := o.Fields[target.Property]
			if !exists {
				curVal = &BilanganVal{Val: 0}
			}
			baseOp := string(ae.Operator[0])
			newVal := ev.evalBinary(baseOp, curVal, val)
			o.Fields[target.Property] = newVal
			return newVal
		}
		if p, ok := obj.(*PetaVal); ok {
			if ae.Operator == "=" {
				p.Entries[target.Property] = val
				return val
			}
			curVal, exists := p.Entries[target.Property]
			if !exists {
				curVal = &BilanganVal{Val: 0}
			}
			baseOp := string(ae.Operator[0])
			newVal := ev.evalBinary(baseOp, curVal, val)
			p.Entries[target.Property] = newVal
			return newVal
		}

	case *ast.IndexExpr:
		container := ev.Eval(target.Left, env)
		idxVal := ev.Eval(target.Index, env)
		if d, ok := container.(*DaftarVal); ok {
			if num, ok := idxVal.(*BilanganVal); ok {
				i := int(num.Val)
				if i >= 0 && i < len(d.Elements) {
					if ae.Operator == "=" {
						d.Elements[i] = val
						return val
					}
					baseOp := string(ae.Operator[0])
					newVal := ev.evalBinary(baseOp, d.Elements[i], val)
					d.Elements[i] = newVal
					return newVal
				}
			}
		}
		if p, ok := container.(*PetaVal); ok {
			key := idxVal.String()
			if ae.Operator == "=" {
				p.Entries[key] = val
				return val
			}
			curVal, exists := p.Entries[key]
			if !exists {
				curVal = &BilanganVal{Val: 0}
			}
			baseOp := string(ae.Operator[0])
			newVal := ev.evalBinary(baseOp, curVal, val)
			p.Entries[key] = newVal
			return newVal
		}
	}

	return KosongInstance
}

func (ev *Evaluator) evalRange(start, end Value) Value {
	sNum, ok1 := start.(*BilanganVal)
	eNum, ok2 := end.(*BilanganVal)
	if !ok1 || !ok2 {
		return &DaftarVal{Elements: []Value{}}
	}

	var elements []Value
	if sNum.Val <= eNum.Val {
		for i := sNum.Val; i <= eNum.Val; i++ {
			elements = append(elements, &BilanganVal{Val: i})
		}
	} else {
		for i := sNum.Val; i >= eNum.Val; i-- {
			elements = append(elements, &BilanganVal{Val: i})
		}
	}

	return &DaftarVal{Elements: elements}
}

func (ev *Evaluator) evalCall(ce *ast.CallExpr, env *Environment) Value {
	// Pemanggilan bawaan tampilkan
	if ident, ok := ce.Function.(*ast.Identifier); ok && ident.Value == "tampilkan" {
		var parts []string
		for _, arg := range ce.Arguments {
			val := ev.Eval(arg, env)
			parts = append(parts, val.String())
		}
		fmt.Fprintln(ev.out, strings.Join(parts, " "))
		return KosongInstance
	}

	// Pemanggilan bawaan tegaskan (uji assertion)
	if ident, ok := ce.Function.(*ast.Identifier); ok && ident.Value == "tegaskan" {
		if len(ce.Arguments) == 0 {
			errVal := &KesalahanVal{Message: "tegaskan() membutuhkan minimal 1 kondisi"}
			ev.LastError = errVal
			return errVal
		}
		cond := ev.Eval(ce.Arguments[0], env)
		msg := "Penegasan gagal"
		if len(ce.Arguments) > 1 {
			msg = ev.Eval(ce.Arguments[1], env).String()
		}
		ev.AssertCount++
		if !isTruthy(cond) {
			errVal := &KesalahanVal{Message: fmt.Sprintf("%s (pada baris %d)", msg, ce.Posisi().Line)}
			ev.LastError = errVal
			return errVal
		}
		return KosongInstance
	}

	fnVal := ev.Eval(ce.Function, env)

	// Pemanggilan pembuatan instance kelas (Constructor)
	if cls, isClass := fnVal.(*KelasVal); isClass {
		obj := &ObjekVal{
			Class:  cls,
			Fields: make(map[string]Value),
		}
		if cls.Constructor != nil {
			cEnv := NewEnclosedEnvironment(cls.Env)
			defer ev.runDefers(cEnv)
			cEnv.Define("ini", obj)
			for i, p := range cls.Constructor.Parameters {
				if i < len(ce.Arguments) {
					cEnv.Define(p.Name.Value, ev.Eval(ce.Arguments[i], env))
				}
			}
			ev.evalBlockStatement(cls.Constructor.Body, cEnv)
		}
		return obj
	}

	// Pemanggilan fungsi bawaan pustaka standar (stdlib)
	if builtin, isBuiltin := fnVal.(*BuiltinFnVal); isBuiltin {
		var argVals []Value
		for _, arg := range ce.Arguments {
			argVals = append(argVals, ev.Eval(arg, env))
		}
		res, err := builtin.Fn(argVals)
		if err != nil {
			return KosongInstance
		}
		return res
	}

	fn, ok := fnVal.(*FungsiVal)
	if !ok {
		return KosongInstance
	}

	callEnv := NewEnclosedEnvironment(fn.Env)
	defer ev.runDefers(callEnv)
	for i, param := range fn.Parameters {
		if i < len(ce.Arguments) {
			argVal := ev.Eval(ce.Arguments[i], env)
			callEnv.Define(param.Name.Value, argVal)
		}
	}

	result := ev.evalBlockStatement(fn.Body, callEnv)
	if ret, ok := result.(*ReturnValue); ok {
		return ret.Value
	}

	return KosongInstance
}

func (ev *Evaluator) runDefers(env *Environment) {
	defers := env.PopDefers()
	for i := len(defers) - 1; i >= 0; i-- {
		ev.Eval(defers[i], env)
	}
}

func (ev *Evaluator) evalCocokkan(cs *ast.CocokkanStmt, env *Environment) Value {
	targetVal := ev.Eval(cs.Target, env)
	for _, c := range cs.Cases {
		patternVal := ev.Eval(c.Pattern, env)
		isMatch := false
		if (targetVal == nil || targetVal.Type() == "Kosong") && (patternVal == nil || patternVal.Type() == "Kosong") {
			isMatch = true
		} else if targetVal != nil && patternVal != nil {
			isMatch = (targetVal.String() == patternVal.String())
		}
		if isMatch {
			return ev.Eval(c.Body, env)
		}
	}
	if cs.Default != nil {
		return ev.Eval(cs.Default, env)
	}
	return KosongInstance
}

func (ev *Evaluator) evalMemberExpr(m *ast.MemberExpr, env *Environment) Value {
	obj := ev.Eval(m.Object, env)
	if m.Safe && (obj == nil || obj.Type() == "Kosong") {
		return KosongInstance
	}
	if mod, ok := obj.(*ModulVal); ok {
		if val, found := mod.Members[m.Property]; found {
			return val
		}
	}
	if o, ok := obj.(*ObjekVal); ok {
		if val, found := o.Fields[m.Property]; found {
			return val
		}
		if methodDecl, found := o.Class.Methods[m.Property]; found {
			methodEnv := NewEnclosedEnvironment(o.Class.Env)
			methodEnv.Define("ini", o)
			return &FungsiVal{
				Name:       methodDecl.Name.Value,
				Parameters: methodDecl.Parameters,
				Body:       methodDecl.Body,
				Env:        methodEnv,
			}
		}
	}
	if p, ok := obj.(*PetaVal); ok {
		if val, found := p.Entries[m.Property]; found {
			return val
		}
	}
	return KosongInstance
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
		filepath.Join("compiler", "backend", "wasm", name+".gku"),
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

	searchRoots := []string{"model", "kendali", "layanan", "gerbang", "rute", "pasokan", "migrasi", "sumber", "compiler", "pustaka", "lib", "../pustaka"}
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

func (ev *Evaluator) evalImportDecl(i *ast.ImportDecl, env *Environment) Value {
	mod := stdlib.GetModule(i.Module.Value)
	if mod == nil {
		targetFile := resolveModulePath(i.Module.Value)
		if targetFile != "" {
			if data, err := os.ReadFile(targetFile); err == nil {
				rep := diagnostics.NewReporter(targetFile, string(data))
				lex := lexer.NewLexer(targetFile, string(data), rep)
				p := parser.NewParser(lex, rep)
				prog := p.ParseProgram()
				if rep.HasErrors() {
					fmt.Fprint(os.Stderr, rep.FormatAll())
					return KosongInstance
				}

				modEnv := NewEnvironment()
				if fn, ok := env.Get("tampilkan"); ok {
					modEnv.Define("tampilkan", fn)
				}
				if fn, ok := env.Get("tegaskan"); ok {
					modEnv.Define("tegaskan", fn)
				}

				ev.evalProgram(prog, modEnv)

				modVal := &ModulVal{
					Name:    i.Module.Value,
					Members: modEnv.All(),
				}
				env.Define(i.Module.Value, modVal)
				for k, v := range modVal.Members {
					env.Define(k, v)
				}
				return modVal
			}
		}
		return KosongInstance
	}

	modVal := &ModulVal{
		Name:    mod.Name,
		Members: make(map[string]Value),
	}

	for k, v := range mod.Members {
		switch val := v.(type) {
		case stdlib.BuiltinFunction:
			modVal.Members[k] = ev.wrapBuiltinFn(val, k)
		case float64:
			modVal.Members[k] = &DesimalVal{Val: val}
		case int64:
			modVal.Members[k] = &BilanganVal{Val: val}
		case string:
			modVal.Members[k] = &TeksVal{Val: val}
		}
	}

	env.Define(i.Module.Value, modVal)
	return modVal
}

func (ev *Evaluator) wrapBuiltinFn(targetFn stdlib.BuiltinFunction, name string) *BuiltinFnVal {
	return &BuiltinFnVal{
		Name: name,
		Fn: func(args []Value) (Value, error) {
			var rawArgs []interface{}
			for _, a := range args {
				switch av := a.(type) {
				case *BilanganVal:
					rawArgs = append(rawArgs, av.Val)
				case *DesimalVal:
					rawArgs = append(rawArgs, av.Val)
				case *TeksVal:
					rawArgs = append(rawArgs, av.Val)
				case *LogikaVal:
					rawArgs = append(rawArgs, av.Val)
				case *DaftarVal:
					rawArgs = append(rawArgs, unwrapValue(av))
				case *PetaVal:
					rawArgs = append(rawArgs, unwrapValue(av))
				case *FungsiVal:
					targetFnVal := av
					callable := func(fnArgs ...interface{}) interface{} {
						callEnv := NewEnclosedEnvironment(targetFnVal.Env)
						for i, param := range targetFnVal.Parameters {
							if i < len(fnArgs) {
								callEnv.Define(param.Name.Value, ev.wrapRawValue(fnArgs[i]))
							}
						}
						res := ev.evalBlockStatement(targetFnVal.Body, callEnv)
						if ret, isRet := res.(*ReturnValue); isRet {
							return unwrapValue(ret.Value)
						}
						if res != nil {
							return unwrapValue(res)
						}
						return nil
					}
					rawArgs = append(rawArgs, callable)
				default:
					rawArgs = append(rawArgs, a.String())
				}
			}
			res, err := targetFn(rawArgs)
			if err != nil {
				return KosongInstance, err
			}
			return ev.wrapRawValue(res), nil
		},
	}
}

func (ev *Evaluator) wrapRawValue(raw interface{}) Value {
	if raw == nil {
		return KosongInstance
	}
	switch v := raw.(type) {
	case Value:
		return v
	case func(...interface{}) interface{}:
		fn := v
		return &BuiltinFnVal{
			Name: "fungsi_kustom",
			Fn: func(args []Value) (Value, error) {
				var rawArgs []interface{}
				for _, a := range args {
					rawArgs = append(rawArgs, unwrapValue(a))
				}
				res := fn(rawArgs...)
				return ev.wrapRawValue(res), nil
			},
		}
	case stdlib.BuiltinFunction:
		return ev.wrapBuiltinFn(v, "fungsi_bawaan")
	case int64:
		return &BilanganVal{Val: v}
	case int:
		return &BilanganVal{Val: int64(v)}
	case float64:
		return &DesimalVal{Val: v}
	case string:
		return &TeksVal{Val: v}
	case bool:
		if v {
			return BenarInstance
		}
		return SalahInstance
	case map[string]interface{}:
		peta := &PetaVal{Entries: make(map[string]Value)}
		for k, val := range v {
			peta.Entries[k] = ev.wrapRawValue(val)
		}
		return peta
	case []interface{}:
		daftar := &DaftarVal{Elements: make([]Value, 0, len(v))}
		for _, el := range v {
			daftar.Elements = append(daftar.Elements, ev.wrapRawValue(el))
		}
		return daftar
	default:
		return &TeksVal{Val: fmt.Sprint(v)}
	}
}

func wrapRawValue(raw interface{}) Value {
	return (&Evaluator{}).wrapRawValue(raw)
}

func unwrapValue(v Value) interface{} {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case *FungsiVal:
		return val
	case *ObjekVal:
		return val
	case *BuiltinFnVal:
		return val
	case *BilanganVal:
		return val.Val
	case *DesimalVal:
		return val.Val
	case *TeksVal:
		return val.Val
	case *KarakterVal:
		return string(val.Val)
	case *LogikaVal:
		return val.Val
	case *DaftarVal:
		list := make([]interface{}, len(val.Elements))
		for i, el := range val.Elements {
			list[i] = unwrapValue(el)
		}
		return list
	case *PetaVal:
		peta := make(map[string]interface{})
		for k, el := range val.Entries {
			peta[k] = unwrapValue(el)
		}
		return peta
	default:
		return v.String()
	}
}

func (ev *Evaluator) evalIndex(left, idx Value) Value {
	if list, ok := left.(*DaftarVal); ok {
		if iNum, ok := idx.(*BilanganVal); ok {
			i := int(iNum.Val)
			if i >= 0 && i < len(list.Elements) {
				return list.Elements[i]
			}
		}
	}
	if p, ok := left.(*PetaVal); ok {
		key := idx.String()
		if val, found := p.Entries[key]; found {
			return val
		}
		return KosongInstance
	}
	if txt, ok := left.(*TeksVal); ok {
		if iNum, ok := idx.(*BilanganVal); ok {
			runes := []rune(txt.Val)
			i := int(iNum.Val)
			if i >= 0 && i < len(runes) {
				return &KarakterVal{Val: runes[i]}
			}
		}
	}
	return KosongInstance
}

func isTruthy(v Value) bool {
	if v == nil {
		return false
	}
	if log, ok := v.(*LogikaVal); ok {
		return log.Val
	}
	if _, ok := v.(*KosongVal); ok {
		return false
	}
	if num, ok := v.(*BilanganVal); ok {
		return num.Val != 0
	}
	return true
}

func boolToLogika(b bool) Value {
	if b {
		return BenarInstance
	}
	return SalahInstance
}
