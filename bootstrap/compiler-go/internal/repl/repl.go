package repl

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"garudaku/bootstrap/internal/banner"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/evaluator"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/semantic"
	"garudaku/bootstrap/internal/stdlib"
)

const Prompt = "garudaku> "
const ContPrompt = "     ...> "

// Start menjalankan loop interaktif Read-Eval-Print Loop (REPL).
func Start(in io.Reader, out io.Writer, version string) {
	scanner := bufio.NewScanner(in)
	env := evaluator.NewEnvironment()
	ev := evaluator.NewEvaluator(out)
	analyzer := semantic.NewAnalyzer(diagnostics.NewReporter("repl", ""))

	for _, line := range banner.GarudaArtLines() {
		fmt.Fprintln(out, "  "+line)
	}
	fmt.Fprintln(out)
	fmt.Fprintf(out, "  GARUDAKU Interaktif REPL (Versi %s)\n", version)
	fmt.Fprintf(out, "  Ketik kode Garudaku untuk evaluasi seketika. Ketik 'keluar' atau 'exit' untuk selesai.\n")
	fmt.Fprintf(out, "  Ketik 'bantuan' untuk panduan singkat.\n\n")

	var buffer strings.Builder

	for {
		if buffer.Len() == 0 {
			fmt.Fprint(out, Prompt)
		} else {
			fmt.Fprint(out, ContPrompt)
		}

		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Perintah khusus REPL
		if buffer.Len() == 0 {
			switch trimmed {
			case "keluar", "exit":
				fmt.Fprintln(out, "Sampai jumpa di Garudaku!")
				return
			case "bantuan", "help":
				printHelp(out)
				continue
			case "bersihkan", "clear":
				fmt.Fprint(out, "\033[H\033[2J")
				continue
			case "modul":
				fmt.Fprintf(out, "Modul Stdlib Tersedia: %s\n", strings.Join(stdlib.ListModules(), ", "))
				continue
			case "":
				continue
			}
		}

		buffer.WriteString(line)
		buffer.WriteString("\n")

		// Deteksi apakah kurung kurawal pembuka belum ditutup
		rawCode := buffer.String()
		if countBraces(rawCode) > 0 {
			continue
		}

		executeInput(rawCode, env, ev, analyzer, out)
		buffer.Reset()
	}
}

func executeInput(source string, env *evaluator.Environment, ev *evaluator.Evaluator, analyzer *semantic.Analyzer, out io.Writer) {
	reporter := diagnostics.NewReporter("repl", source)
	lex := lexer.NewLexer("repl", source, reporter)
	p := parser.NewParser(lex, reporter)
	prog := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Fprint(out, reporter.FormatAll())
		return
	}

	analyzer.ResetReporter(reporter)
	analyzer.Analyze(prog)

	if reporter.HasErrors() {
		fmt.Fprint(out, reporter.FormatAll())
		return
	}

	result := ev.Eval(prog, env)
	if result != nil && result.Type() != "Kosong" {
		fmt.Fprintf(out, "=> %s\n", result.String())
	}
}

func countBraces(code string) int {
	depth := 0
	inString := false
	for i := 0; i < len(code); i++ {
		ch := code[i]
		if ch == '"' && (i == 0 || code[i-1] != '\\') {
			inString = !inString
			continue
		}
		if !inString {
			if ch == '{' {
				depth++
			} else if ch == '}' {
				depth--
			}
		}
	}
	return depth
}

func printHelp(out io.Writer) {
	fmt.Fprintln(out, "\nPanduan Cepat REPL Garudaku:")
	fmt.Fprintln(out, "  tetapkan x = 100            Mendeklarasikan variabel")
	fmt.Fprintln(out, "  tampilkan(\"Halo\")           Mencetak output")
	fmt.Fprintln(out, "  gunakan matematika          Mengimpor modul pustaka standar")
	fmt.Fprintln(out, "  matematika.akar(25)         Memanggil fungsi pustaka")
	fmt.Fprintln(out, "  modul                       Melihat daftar modul stdlib bawaan")
	fmt.Fprintln(out, "  bersihkan                   Membersihkan layar terminal")
	fmt.Fprintln(out, "  keluar                      Keluar dari sesi REPL")
	fmt.Fprintln(out)
}
