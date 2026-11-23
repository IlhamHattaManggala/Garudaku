package ir

import "fmt"

// OpCode merepresentasikan kode operasi Intermediate Representation (Three-Address Code).
type OpCode int

const (
	OpConst OpCode = iota // dest = konstan
	OpAssign              // dest = src1
	OpAdd                 // dest = src1 + src2
	OpSub                 // dest = src1 - src2
	OpMul                 // dest = src1 * src2
	OpDiv                 // dest = src1 / src2
	OpMod                 // dest = src1 % src2
	OpNeg                 // dest = -src1
	OpNot                 // dest = !src1
	OpEq                  // dest = src1 == src2
	OpNeq                 // dest = src1 != src2
	OpLt                  // dest = src1 < src2
	OpLte                 // dest = src1 <= src2
	OpGt                  // dest = src1 > src2
	OpGte                 // dest = src1 >= src2
	OpLabel               // L1:
	OpJump                // lompat L1
	OpJumpIfFalse         // jika_salah cond lompat L1
	OpParam               // argumen pemanggilan fungsi
	OpCall                // dest = panggil fn, n_args
	OpReturn              // kembalikan val
	OpPrint               // cetak val
)

// Instruction merepresentasikan satu instruksi Three-Address Code.
type Instruction struct {
	Op   OpCode
	Dest string
	Src1 string
	Src2 string
}

func (i Instruction) String() string {
	switch i.Op {
	case OpConst:
		return fmt.Sprintf("  %-6s = %s", i.Dest, i.Src1)
	case OpAssign:
		return fmt.Sprintf("  %-6s = %s", i.Dest, i.Src1)
	case OpAdd:
		return fmt.Sprintf("  %-6s = %s + %s", i.Dest, i.Src1, i.Src2)
	case OpSub:
		return fmt.Sprintf("  %-6s = %s - %s", i.Dest, i.Src1, i.Src2)
	case OpMul:
		return fmt.Sprintf("  %-6s = %s * %s", i.Dest, i.Src1, i.Src2)
	case OpDiv:
		return fmt.Sprintf("  %-6s = %s / %s", i.Dest, i.Src1, i.Src2)
	case OpMod:
		return fmt.Sprintf("  %-6s = %s %% %s", i.Dest, i.Src1, i.Src2)
	case OpNeg:
		return fmt.Sprintf("  %-6s = -%s", i.Dest, i.Src1)
	case OpNot:
		return fmt.Sprintf("  %-6s = !%s", i.Dest, i.Src1)
	case OpEq:
		return fmt.Sprintf("  %-6s = %s == %s", i.Dest, i.Src1, i.Src2)
	case OpNeq:
		return fmt.Sprintf("  %-6s = %s != %s", i.Dest, i.Src1, i.Src2)
	case OpLt:
		return fmt.Sprintf("  %-6s = %s < %s", i.Dest, i.Src1, i.Src2)
	case OpLte:
		return fmt.Sprintf("  %-6s = %s <= %s", i.Dest, i.Src1, i.Src2)
	case OpGt:
		return fmt.Sprintf("  %-6s = %s > %s", i.Dest, i.Src1, i.Src2)
	case OpGte:
		return fmt.Sprintf("  %-6s = %s >= %s", i.Dest, i.Src1, i.Src2)
	case OpLabel:
		return fmt.Sprintf("%s:", i.Dest)
	case OpJump:
		return fmt.Sprintf("  lompat %s", i.Dest)
	case OpJumpIfFalse:
		return fmt.Sprintf("  jika_salah %s lompat %s", i.Src1, i.Dest)
	case OpParam:
		return fmt.Sprintf("  param %s", i.Src1)
	case OpCall:
		return fmt.Sprintf("  %-6s = panggil %s, %s", i.Dest, i.Src1, i.Src2)
	case OpReturn:
		if i.Src1 != "" {
			return fmt.Sprintf("  kembalikan %s", i.Src1)
		}
		return "  kembalikan"
	case OpPrint:
		return fmt.Sprintf("  cetak %s", i.Src1)
	default:
		return "  NOP"
	}
}

