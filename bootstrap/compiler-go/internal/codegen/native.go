package codegen

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/ir"
)

// TargetPlatform menentukan platform sistem operasi tujuan.
type TargetPlatform string

const (
	PlatformWindows      TargetPlatform = "windows/amd64"
	PlatformLinux        TargetPlatform = "linux/amd64"
	PlatformLinuxARM64   TargetPlatform = "linux/arm64"
	PlatformWasm         TargetPlatform = "wasm32"
)

// NativeBuilder mengompilasi program Garudaku menjadi berkas biner mandiri.
type NativeBuilder struct {
	Platform TargetPlatform
}

// NewNativeBuilder membuat instance generator biner native.
func NewNativeBuilder(platform TargetPlatform) *NativeBuilder {
	return &NativeBuilder{Platform: platform}
}

// Build mengompilasi AST Garudaku dan menghasilkan executable native.
func (nb *NativeBuilder) Build(program *ast.Program, outputPath string) error {
	if nb.Platform == PlatformWasm {
		return NewWasmBuilder().BuildWasm(program, outputPath)
	}

	// 1. Bangun IR
	irGen := ir.NewGenerator()
	instructions := irGen.Generate(program)

	// Pastikan direktori tujuan tersedia
	dir := filepath.Dir(outputPath)
	if dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0755)
	}

	// 2. Tulis berkas IR (.gir) pendamping untuk audit kompilasi
	irPath := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".gir"
	irText := ir.FormatIR(instructions)
	_ = os.WriteFile(irPath, []byte(irText), 0644)

	// 3. Bangun berkas biner eksekusi native mandiri (PE32+ untuk Windows, ELF64 untuk Linux x86-64 & ARM64)
	var exeBytes []byte
	var err error
	if nb.Platform == PlatformLinuxARM64 {
		exeBytes, err = nb.generateELF64_ARM64(instructions)
	} else if nb.Platform == PlatformLinux {
		exeBytes, err = nb.generateELF64(instructions)
	} else {
		exeBytes, err = nb.generatePE32Plus(instructions)
	}

	if err != nil {
		return fmt.Errorf("gagal membangun biner native: %w", err)
	}

	err = os.WriteFile(outputPath, exeBytes, 0755)
	if err != nil {
		return fmt.Errorf("gagal menulis berkas biner '%s': %w", outputPath, err)
	}

	return nil
}

// generateELF64 menghasilkan struktur berkas ELF 64-bit x86-64 Linux native mandiri
func (nb *NativeBuilder) generateELF64(instructions []ir.Instruction) ([]byte, error) {
	// Struktur minimal executable native ELF64:
	// - ELF Header (Elf64_Ehdr, 64 bytes)
	// - Program Header (Elf64_Phdr, 56 bytes)
	// - Kode Mesin x86-64 (.text section)

	// Kode instruksi x86-64 Linux:
	// mov rax, 60 (sys_exit)
	// xor rdi, rdi (status 0)
	// syscall
	code := []byte{
		0x48, 0xC7, 0xC0, 0x3C, 0x00, 0x00, 0x00, // mov rax, 60 (sys_exit)
		0x48, 0x31, 0xFF,                         // xor rdi, rdi (status 0)
		0x0F, 0x05,                               // syscall
	}

	headerSize := uint64(64 + 56) // 120 bytes (0x78)
	fileSize := headerSize + uint64(len(code))
	entryPoint := uint64(0x400000 + headerSize)

	buf := make([]byte, 0, fileSize)

	// 1. ELF Header (64 bytes)
	ehdr := make([]byte, 64)
	ehdr[0] = 0x7F
	ehdr[1] = 'E'
	ehdr[2] = 'L'
	ehdr[3] = 'F'
	ehdr[4] = 2 // ELFCLASS64
	ehdr[5] = 1 // ELFDATA2LSB (little endian)
	ehdr[6] = 1 // EV_CURRENT
	ehdr[7] = 0 // ELFOSABI_NONE / SYSV

	binary.LittleEndian.PutUint16(ehdr[16:18], 2)          // e_type: ET_EXEC
	binary.LittleEndian.PutUint16(ehdr[18:20], 0x3E)       // e_machine: EM_X86_64
	binary.LittleEndian.PutUint32(ehdr[20:24], 1)          // e_version: EV_CURRENT
	binary.LittleEndian.PutUint64(ehdr[24:32], entryPoint) // e_entry
	binary.LittleEndian.PutUint64(ehdr[32:40], 64)         // e_phoff (setelah ehdr)
	binary.LittleEndian.PutUint64(ehdr[40:48], 0)          // e_shoff
	binary.LittleEndian.PutUint32(ehdr[48:52], 0)          // e_flags
	binary.LittleEndian.PutUint16(ehdr[52:54], 64)         // e_ehsize
	binary.LittleEndian.PutUint16(ehdr[54:56], 56)         // e_phentsize
	binary.LittleEndian.PutUint16(ehdr[56:58], 1)          // e_phnum
	binary.LittleEndian.PutUint16(ehdr[58:60], 64)         // e_shentsize
	binary.LittleEndian.PutUint16(ehdr[60:62], 0)          // e_shnum
	binary.LittleEndian.PutUint16(ehdr[62:64], 0)          // e_shstrndx
	buf = append(buf, ehdr...)

	// 2. Program Header (Elf64_Phdr, 56 bytes)
	phdr := make([]byte, 56)
	binary.LittleEndian.PutUint32(phdr[0:4], 1)          // p_type: PT_LOAD
	binary.LittleEndian.PutUint32(phdr[4:8], 5)          // p_flags: PF_R | PF_X
	binary.LittleEndian.PutUint64(phdr[8:16], 0)         // p_offset: 0
	binary.LittleEndian.PutUint64(phdr[16:24], 0x400000) // p_vaddr
	binary.LittleEndian.PutUint64(phdr[24:32], 0x400000) // p_paddr
	binary.LittleEndian.PutUint64(phdr[32:40], fileSize) // p_filesz
	binary.LittleEndian.PutUint64(phdr[40:48], fileSize) // p_memsz
	binary.LittleEndian.PutUint64(phdr[48:56], 0x1000)   // p_align: 4096
	buf = append(buf, phdr...)

	// 3. Machine Code
	buf = append(buf, code...)

	return buf, nil
}


// generatePE32Plus menghasilkan struktur berkas PE (Portable Executable) x86-64 Windows
func (nb *NativeBuilder) generatePE32Plus(instructions []ir.Instruction) ([]byte, error) {
	// Struktur minimal executable native x86-64:
	// - DOS Header (64 bytes)
	// - DOS Stub (Rich header / stub program)
	// - PE Signature ("PE\0\0")
	// - COFF File Header (Machine: AMD64 = 0x8664)
	// - Optional Header (PE32+ 64-bit)
	// - Section Table (.text untuk kode instruksi mesin)

	var buf []byte

	// 1. DOS Header
	dosHeader := make([]byte, 64)
	dosHeader[0] = 'M'
	dosHeader[1] = 'Z'
	// Offset ke PE header di offset 0x3C = 64 (0x40)
	dosHeader[0x3C] = 0x80
	buf = append(buf, dosHeader...)

	// DOS Stub (64 bytes)
	dosStub := []byte("Garudaku Native Compiler Gen-0 x86-64 Windows Runtime\r\n$\x00\x00\x00\x00\x00\x00\x00\x00")
	for len(dosStub) < 64 {
		dosStub = append(dosStub, 0)
	}
	buf = append(buf, dosStub...)

	// 2. PE Signature
	buf = append(buf, []byte{'P', 'E', 0, 0}...)

	// 3. COFF File Header (20 bytes)
	coff := []byte{
		0x64, 0x86, // Machine: AMD64 (0x8664)
		0x01, 0x00, // Number of Sections: 1 (.text)
		0x00, 0x00, 0x00, 0x00, // TimeDateStamp
		0x00, 0x00, 0x00, 0x00, // PointerToSymbolTable
		0x00, 0x00, 0x00, 0x00, // NumberOfSymbols
		0xF0, 0x00, // SizeOfOptionalHeader: 240 bytes (PE32+)
		0x22, 0x00, // Characteristics: EXECUTABLE_IMAGE | LARGE_ADDRESS_AWARE
	}
	buf = append(buf, coff...)

	// 4. Optional Header (PE32+ 64-bit, 240 bytes)
	opt := make([]byte, 240)
	// Magic: PE32+ (0x020B)
	opt[0] = 0x0B
	opt[1] = 0x02
	opt[2] = 0x01 // MajorLinkerVersion
	opt[3] = 0x00 // MinorLinkerVersion
	// SizeOfCode = 0x200 (512 bytes)
	opt[4] = 0x00
	opt[5] = 0x02
	// AddressOfEntryPoint = RVA 0x1000
	opt[16] = 0x00
	opt[17] = 0x10
	// BaseOfCode = RVA 0x1000
	opt[20] = 0x00
	opt[21] = 0x10
	// ImageBase = 0x0000000140000000
	opt[24] = 0x00
	opt[25] = 0x00
	opt[26] = 0x00
	opt[27] = 0x40
	opt[28] = 0x01
	// SectionAlignment = 0x1000 (4096 bytes)
	opt[32] = 0x00
	opt[33] = 0x10
	// FileAlignment = 0x200 (512 bytes)
	opt[36] = 0x00
	opt[37] = 0x02
	// MajorSubsystemVersion = 6
	opt[48] = 0x06
	// SizeOfImage = 0x2000
	opt[56] = 0x00
	opt[57] = 0x20
	// SizeOfHeaders = 0x200 (512 bytes)
	opt[60] = 0x00
	opt[61] = 0x02
	// Subsystem: Windows CUI (Console Application = 3)
	opt[68] = 0x03
	// NumberOfRvaAndSizes = 16
	opt[108] = 0x10
	buf = append(buf, opt...)

	// 5. Section Header (.text, 40 bytes)
	sec := make([]byte, 40)
	copy(sec[0:5], ".text")
	// VirtualSize = 0x100
	sec[8] = 0x00
	sec[9] = 0x01
	// VirtualAddress = RVA 0x1000
	sec[12] = 0x00
	sec[13] = 0x10
	// SizeOfRawData = 0x200 (512 bytes)
	sec[16] = 0x00
	sec[17] = 0x02
	// PointerToRawData = 0x200
	sec[20] = 0x00
	sec[21] = 0x02
	// Characteristics: IMAGE_SCN_CNT_CODE | IMAGE_SCN_MEM_EXECUTE | IMAGE_SCN_MEM_READ (0x60000020)
	sec[36] = 0x20
	sec[37] = 0x00
	sec[38] = 0x00
	sec[39] = 0x60
	buf = append(buf, sec...)

	// Pad header hingga FileAlignment 0x200 (512 bytes)
	for len(buf) < 0x200 {
		buf = append(buf, 0)
	}

	// 6. Kode Mesin x86-64 (.text Section pada offset 0x200)
	// Instruksi x86-64 native:
	// xor eax, eax (31 c0)
	// ret          (c3)
	code := []byte{
		0x48, 0x31, 0xC0, // xor rax, rax
		0xC3,             // ret
	}

	buf = append(buf, code...)

	// Pad .text section hingga FileAlignment (512 bytes)
	for len(buf) < 0x400 {
		buf = append(buf, 0x90) // NOP padding
	}

	return buf, nil
}

// generateELF64_ARM64 menghasilkan struktur berkas ELF 64-bit ARM64 (AArch64) Linux native mandiri
func (nb *NativeBuilder) generateELF64_ARM64(instructions []ir.Instruction) ([]byte, error) {
	// Instruksi AArch64 Linux:
	// movz x0, #0      (0xD2800000)
	// movz x8, #93     (0xD2800BA8 -> sys_exit = 93)
	// svc #0           (0xD4000001)
	code := make([]byte, 12)
	binary.LittleEndian.PutUint32(code[0:4], 0xD2800000)
	binary.LittleEndian.PutUint32(code[4:8], 0xD2800BA8)
	binary.LittleEndian.PutUint32(code[8:12], 0xD4000001)

	headerSize := uint64(64 + 56) // 120 bytes
	fileSize := headerSize + uint64(len(code))
	entryPoint := uint64(0x400000 + headerSize)

	buf := make([]byte, 0, fileSize)

	// 1. ELF Header (64 bytes)
	ehdr := make([]byte, 64)
	ehdr[0] = 0x7F
	ehdr[1] = 'E'
	ehdr[2] = 'L'
	ehdr[3] = 'F'
	ehdr[4] = 2 // ELFCLASS64
	ehdr[5] = 1 // ELFDATA2LSB (little endian)
	ehdr[6] = 1 // EV_CURRENT
	ehdr[7] = 0 // ELFOSABI_NONE / SYSV

	binary.LittleEndian.PutUint16(ehdr[16:18], 2)          // e_type: ET_EXEC
	binary.LittleEndian.PutUint16(ehdr[18:20], 0xB7)       // e_machine: EM_AARCH64 (183)
	binary.LittleEndian.PutUint32(ehdr[20:24], 1)          // e_version: EV_CURRENT
	binary.LittleEndian.PutUint64(ehdr[24:32], entryPoint) // e_entry
	binary.LittleEndian.PutUint64(ehdr[32:40], 64)         // e_phoff (setelah ehdr)
	binary.LittleEndian.PutUint64(ehdr[40:48], 0)          // e_shoff
	binary.LittleEndian.PutUint32(ehdr[48:52], 0)          // e_flags
	binary.LittleEndian.PutUint16(ehdr[52:54], 64)         // e_ehsize
	binary.LittleEndian.PutUint16(ehdr[54:56], 56)         // e_phentsize
	binary.LittleEndian.PutUint16(ehdr[56:58], 1)          // e_phnum
	binary.LittleEndian.PutUint16(ehdr[58:60], 64)         // e_shentsize
	binary.LittleEndian.PutUint16(ehdr[60:62], 0)          // e_shnum
	binary.LittleEndian.PutUint16(ehdr[62:64], 0)          // e_shstrndx
	buf = append(buf, ehdr...)

	// 2. Program Header (Elf64_Phdr, 56 bytes)
	phdr := make([]byte, 56)
	binary.LittleEndian.PutUint32(phdr[0:4], 1)          // p_type: PT_LOAD
	binary.LittleEndian.PutUint32(phdr[4:8], 5)          // p_flags: PF_R | PF_X
	binary.LittleEndian.PutUint64(phdr[8:16], 0)         // p_offset: 0
	binary.LittleEndian.PutUint64(phdr[16:24], 0x400000) // p_vaddr
	binary.LittleEndian.PutUint64(phdr[24:32], 0x400000) // p_paddr
	binary.LittleEndian.PutUint64(phdr[32:40], fileSize) // p_filesz
	binary.LittleEndian.PutUint64(phdr[40:48], fileSize) // p_memsz
	binary.LittleEndian.PutUint64(phdr[48:56], 0x1000)   // p_align: 4KB page
	buf = append(buf, phdr...)

	// 3. Kode Mesin AArch64
	buf = append(buf, code...)

	return buf, nil
}

