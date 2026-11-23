package codegen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/ir"
)

// WasmBuilder mengompilasi program Garudaku menjadi berkas biner WebAssembly (.wasm) mandiri.
type WasmBuilder struct{}

// NewWasmBuilder membuat instance compiler WebAssembly baru.
func NewWasmBuilder() *WasmBuilder {
	return &WasmBuilder{}
}

// BuildWasm mengompilasi AST Garudaku ke berkas biner WebAssembly standar.
func (wb *WasmBuilder) BuildWasm(prog *ast.Program, outputPath string) error {
	irGen := ir.NewGenerator()
	instructions := irGen.Generate(prog)

	wasmData, err := wb.generateWasmBinary(prog, instructions)
	if err != nil {
		return fmt.Errorf("gagal menghasilkan WebAssembly: %w", err)
	}

	dir := filepath.Dir(outputPath)
	if dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0755)
	}

	err = os.WriteFile(outputPath, wasmData, 0644)
	if err != nil {
		return err
	}

	// Buat pelari HTML pendamping (.html) secara otomatis
	htmlPath := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".html"
	wasmFileName := filepath.Base(outputPath)
	htmlContent := wb.generateHTMLRunner(wasmFileName)
	_ = os.WriteFile(htmlPath, []byte(htmlContent), 0644)

	return nil
}

func (wb *WasmBuilder) generateWasmBinary(prog *ast.Program, instructions []ir.Instruction) ([]byte, error) {
	var buf bytes.Buffer

	// 1. Magic Header & Version (Wasm MVP binary standard)
	// \0asm (0x00, 0x61, 0x73, 0x6d)
	buf.Write([]byte{0x00, 0x61, 0x73, 0x6D})
	// Version 1 (0x01, 0x00, 0x00, 0x00)
	buf.Write([]byte{0x01, 0x00, 0x00, 0x00})

	// 2. Type Section (Section ID 1)
	// Tipe 0: (i64) -> ()      [untuk env.cetak_bilangan]
	// Tipe 1: (i32, i32) -> () [untuk env.cetak_teks (ptr, len)]
	// Tipe 2: () -> ()         [untuk _start / utama tanpa kembalian]
	// Tipe 3: () -> (i64)      [untuk _start / fungsi kalkulasi angka]
	var typeSec bytes.Buffer
	typeCount := 4
	typeSec.Write(encodeULEB128(uint32(typeCount)))

	// Type 0: func(i64) -> void
	typeSec.WriteByte(0x60)
	typeSec.Write(encodeULEB128(1))
	typeSec.WriteByte(0x7E) // i64
	typeSec.Write(encodeULEB128(0))

	// Type 1: func(i32, i32) -> void
	typeSec.WriteByte(0x60)
	typeSec.Write(encodeULEB128(2))
	typeSec.WriteByte(0x7F) // i32
	typeSec.WriteByte(0x7F) // i32
	typeSec.Write(encodeULEB128(0))

	// Type 2: func() -> void
	typeSec.WriteByte(0x60)
	typeSec.Write(encodeULEB128(0))
	typeSec.Write(encodeULEB128(0))

	// Type 3: func() -> i64
	typeSec.WriteByte(0x60)
	typeSec.Write(encodeULEB128(0))
	typeSec.Write(encodeULEB128(1))
	typeSec.WriteByte(0x7E) // i64

	writeSection(&buf, 1, typeSec.Bytes())

	// 3. Import Section (Section ID 2)
	// env.cetak_bilangan (Type 0)
	// env.cetak_teks     (Type 1)
	var importSec bytes.Buffer
	importCount := 2
	importSec.Write(encodeULEB128(uint32(importCount)))

	// Import 0: env.cetak_bilangan
	writeString(&importSec, "env")
	writeString(&importSec, "cetak_bilangan")
	importSec.WriteByte(0x00) // Kind: Function
	importSec.Write(encodeULEB128(0))

	// Import 1: env.cetak_teks
	writeString(&importSec, "env")
	writeString(&importSec, "cetak_teks")
	importSec.WriteByte(0x00) // Kind: Function
	importSec.Write(encodeULEB128(1))

	writeSection(&buf, 2, importSec.Bytes())

	// 4. Function Section (Section ID 3)
	// Mendefinisikan tipe fungsi lokal (Indeks fungsi dimulai setelah import, jadi indeks 2 adalah _start)
	var funcSec bytes.Buffer
	funcSec.Write(encodeULEB128(1))   // 1 fungsi lokal (_start)
	funcSec.Write(encodeULEB128(3))   // Tipe 3: () -> i64
	writeSection(&buf, 3, funcSec.Bytes())

	// 5. Memory Section (Section ID 5)
	// 1 halaman linear memory (64 KB)
	var memSec bytes.Buffer
	memSec.Write(encodeULEB128(1))
	memSec.WriteByte(0x00) // flags: min only
	memSec.Write(encodeULEB128(1)) // min 1 page
	writeSection(&buf, 5, memSec.Bytes())

	// 6. Export Section (Section ID 7)
	// Ekspor linear memory ("memori") dan fungsi utama ("utama", "_start")
	var exportSec bytes.Buffer
	exportCount := 3
	exportSec.Write(encodeULEB128(uint32(exportCount)))

	// Export memory
	writeString(&exportSec, "memori")
	exportSec.WriteByte(0x02) // Memory kind
	exportSec.Write(encodeULEB128(0))

	// Export "_start" (Function index 2)
	writeString(&exportSec, "_start")
	exportSec.WriteByte(0x00) // Function kind
	exportSec.Write(encodeULEB128(2))

	// Export "utama" (Function index 2)
	writeString(&exportSec, "utama")
	exportSec.WriteByte(0x00) // Function kind
	exportSec.Write(encodeULEB128(2))

	writeSection(&buf, 7, exportSec.Bytes())

	// 7. Kumpulkan literal teks untuk Data Section
	stringOffsets := make(map[string]int)
	var stringData bytes.Buffer
	currentOffset := 1024 // Mulai pada offset aman 1024 byte

	for _, inst := range instructions {
		if inst.Op == ir.OpPrint {
			arg := inst.Src1
			if strings.HasPrefix(arg, "\"") && strings.HasSuffix(arg, "\"") {
				raw := strings.Trim(arg, "\"")
				if _, ok := stringOffsets[raw]; !ok {
					stringOffsets[raw] = currentOffset
					stringData.WriteString(raw)
					currentOffset += len(raw)
				}
			}
		}
	}

	// 8. Data Section (Section ID 11) jika ada string literal
	if stringData.Len() > 0 {
		var dataSec bytes.Buffer
		dataSec.Write(encodeULEB128(1)) // 1 segmen data
		dataSec.Write(encodeULEB128(0)) // Memory index 0
		// Instruksi offset: i32.const 1024, end
		dataSec.WriteByte(0x41) // i32.const
		dataSec.Write(encodeSLEB128(1024))
		dataSec.WriteByte(0x0B) // end

		dataSec.Write(encodeULEB128(uint32(stringData.Len())))
		dataSec.Write(stringData.Bytes())

		writeSection(&buf, 11, dataSec.Bytes())
	}

	// 9. Code Section (Section ID 10)
	// Berisi bytecode instruksi Wasm untuk fungsi _start / utama
	var codeSec bytes.Buffer
	codeSec.Write(encodeULEB128(1)) // 1 tubuh fungsi

	var body bytes.Buffer
	// Deklarasi variabel lokal di dalam fungsi: 1 grup i64 untuk menyimpan register temporer (r0 - r15)
	body.Write(encodeULEB128(1))  // 1 deklarasi lokal
	body.Write(encodeULEB128(16)) // 16 variabel i64
	body.WriteByte(0x7E)          // tipe i64

	// Terjemahkan instruksi IR ke Wasm Bytecode
	for _, inst := range instructions {
		switch inst.Op {
		case ir.OpConst, ir.OpAssign:
			wb.emitOperand(&body, inst.Src1)
			regIdx := parseRegisterIndex(inst.Dest)
			body.WriteByte(0x21) // local.set
			body.Write(encodeULEB128(uint32(regIdx)))

		case ir.OpAdd:
			wb.emitOperand(&body, inst.Src1)
			wb.emitOperand(&body, inst.Src2)
			body.WriteByte(0x7C) // i64.add
			regIdx := parseRegisterIndex(inst.Dest)
			body.WriteByte(0x21) // local.set
			body.Write(encodeULEB128(uint32(regIdx)))

		case ir.OpSub:
			wb.emitOperand(&body, inst.Src1)
			wb.emitOperand(&body, inst.Src2)
			body.WriteByte(0x7D) // i64.sub
			regIdx := parseRegisterIndex(inst.Dest)
			body.WriteByte(0x21) // local.set
			body.Write(encodeULEB128(uint32(regIdx)))

		case ir.OpMul:
			wb.emitOperand(&body, inst.Src1)
			wb.emitOperand(&body, inst.Src2)
			body.WriteByte(0x7E) // i64.mul
			regIdx := parseRegisterIndex(inst.Dest)
			body.WriteByte(0x21) // local.set
			body.Write(encodeULEB128(uint32(regIdx)))

		case ir.OpDiv:
			wb.emitOperand(&body, inst.Src1)
			wb.emitOperand(&body, inst.Src2)
			body.WriteByte(0x7F) // i64.div_s
			regIdx := parseRegisterIndex(inst.Dest)
			body.WriteByte(0x21) // local.set
			body.Write(encodeULEB128(uint32(regIdx)))

		case ir.OpPrint:
			arg := inst.Src1
			if strings.HasPrefix(arg, "\"") && strings.HasSuffix(arg, "\"") {
				raw := strings.Trim(arg, "\"")
				offset := stringOffsets[raw]
				length := len(raw)

				// Panggil env.cetak_teks(offset, length) -> Func index 1
				body.WriteByte(0x41) // i32.const offset
				body.Write(encodeSLEB128(int64(offset)))
				body.WriteByte(0x41) // i32.const length
				body.Write(encodeSLEB128(int64(length)))
				body.WriteByte(0x10) // call
				body.Write(encodeULEB128(1)) // import index 1
			} else {
				wb.emitOperand(&body, arg)
				body.WriteByte(0x10) // call
				body.Write(encodeULEB128(0)) // import index 0 (env.cetak_bilangan)
			}

		case ir.OpReturn:
			if inst.Src1 != "" {
				wb.emitOperand(&body, inst.Src1)
			} else {
				body.WriteByte(0x42) // i64.const 0
				body.Write(encodeSLEB128(0))
			}
			body.WriteByte(0x0F) // return
		}
	}

	// Default return 0 jika tidak ada explicit return
	body.WriteByte(0x42) // i64.const 0
	body.Write(encodeSLEB128(0))
	body.WriteByte(0x0B) // end of function

	// Tulis ukuran tubuh fungsi
	codeSec.Write(encodeULEB128(uint32(body.Len())))
	codeSec.Write(body.Bytes())

	writeSection(&buf, 10, codeSec.Bytes())

	return buf.Bytes(), nil
}

func (wb *WasmBuilder) emitOperand(buf *bytes.Buffer, op string) {
	if strings.HasPrefix(op, "t") || strings.HasPrefix(op, "r") {
		idx := parseRegisterIndex(op)
		buf.WriteByte(0x20) // local.get
		buf.Write(encodeULEB128(uint32(idx)))
	} else {
		// Literal angka
		var val int64
		fmt.Sscanf(op, "%d", &val)
		buf.WriteByte(0x42) // i64.const
		buf.Write(encodeSLEB128(val))
	}
}

func (wb *WasmBuilder) emitExprToWasm(buf *bytes.Buffer, valStr string) {
	var val int64
	if _, err := fmt.Sscanf(valStr, "%d", &val); err == nil {
		buf.WriteByte(0x42) // i64.const
		buf.Write(encodeSLEB128(val))
	} else {
		buf.WriteByte(0x42)
		buf.Write(encodeSLEB128(0))
	}
}

func parseRegisterIndex(reg string) int {
	var idx int
	if strings.HasPrefix(reg, "t") {
		fmt.Sscanf(reg, "t%d", &idx)
	} else if strings.HasPrefix(reg, "r") {
		fmt.Sscanf(reg, "r%d", &idx)
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= 16 {
		idx = 15
	}
	return idx
}

func writeSection(buf *bytes.Buffer, sectionID byte, payload []byte) {
	buf.WriteByte(sectionID)
	buf.Write(encodeULEB128(uint32(len(payload))))
	buf.Write(payload)
}

func writeString(buf *bytes.Buffer, s string) {
	buf.Write(encodeULEB128(uint32(len(s))))
	buf.WriteString(s)
}

func encodeULEB128(n uint32) []byte {
	var out []byte
	for {
		b := byte(n & 0x7F)
		n >>= 7
		if n != 0 {
			b |= 0x80
		}
		out = append(out, b)
		if n == 0 {
			break
		}
	}
	return out
}

func encodeSLEB128(n int64) []byte {
	var out []byte
	more := true
	for more {
		b := byte(n & 0x7F)
		n >>= 7
		signBit := (b & 0x40) != 0
		if (n == 0 && !signBit) || (n == -1 && signBit) {
			more = false
		} else {
			b |= 0x80
		}
		out = append(out, b)
	}
	return out
}

func (wb *WasmBuilder) generateHTMLRunner(wasmFileName string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <title>Garudaku WebAssembly Runner</title>
  <style>
    body { font-family: monospace; background: #0f172a; color: #f8fafc; padding: 24px; }
    h1 { color: #38bdf8; font-size: 1.25rem; }
    #konsol { background: #020617; border: 1px solid #334155; border-radius: 6px; padding: 16px; min-height: 200px; white-space: pre-wrap; margin-top: 16px; }
    .status { color: #94a3b8; font-size: 0.9rem; margin-top: 8px; }
  </style>
</head>
<body>
  <h1>[Garudaku Wasm Runner] Berkas: %s</h1>
  <div class="status">Menjalankan modul WebAssembly mandiri tanpa runtime eksternal...</div>
  <div id="konsol"></div>

  <script>
    const konsol = document.getElementById("konsol");
    function cetak(teks) {
      konsol.textContent += teks + "\n";
    }

    let memoryInstance = null;

    const importObject = {
      env: {
        cetak_bilangan: function(num) {
          cetak("[Keluaran Bilangan]: " + num);
        },
        cetak_teks: function(ptr, len) {
          if (!memoryInstance) return;
          const bytes = new Uint8Array(memoryInstance.buffer, ptr, len);
          const str = new TextDecoder("utf-8").decode(bytes);
          cetak(str);
        }
      }
    };

    fetch("%s")
      .then(response => response.arrayBuffer())
      .then(bytes => WebAssembly.instantiate(bytes, importObject))
      .then(results => {
        memoryInstance = results.instance.exports.memori;
        cetak("[WASM] Modul berhasil diinisialisasi.");
        const hasil = results.instance.exports._start();
        cetak("[WASM] Eksekusi selesai. Nilai balik: " + hasil);
      })
      .catch(err => {
        cetak("[GALAT WASM]: " + err);
      });
  </script>
</body>
</html>
`, wasmFileName, wasmFileName)
}
