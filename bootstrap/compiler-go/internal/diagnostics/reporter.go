package diagnostics

import (
	"fmt"
	"strings"

	"garudaku/bootstrap/internal/token"
)

// DiagnosticSeverity menentukan tingkat keparahan laporan.
type DiagnosticSeverity int

const (
	SeverityError DiagnosticSeverity = iota
	SeverityWarning
	SeverityInfo
)

// Diagnostic merepresentasikan satu catatan kesalahan atau peringatan.
type Diagnostic struct {
	Severity   DiagnosticSeverity
	Message    string
	Position   token.Position
	Suggestion string
}

// String memformat laporan diagnostik dengan posisi dan pesan.
func (d Diagnostic) String() string {
	var prefix string
	switch d.Severity {
	case SeverityError:
		prefix = "Kesalahan"
	case SeverityWarning:
		prefix = "Peringatan"
	case SeverityInfo:
		prefix = "Info"
	}

	return fmt.Sprintf("[%s] %s di %s", prefix, d.Message, d.Position.String())
}

// Reporter mengumpulkan dan memformat seluruh diagnostik kompilasi.
type Reporter struct {
	filename    string
	sourceLines []string
	diagnostics []Diagnostic
}

// NewReporter membuat instance Reporter baru dengan teks kode sumber.
func NewReporter(filename string, source string) *Reporter {
	// Normalisasi CRLF ke LF
	normalized := strings.ReplaceAll(source, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	return &Reporter{
		filename:    filename,
		sourceLines: lines,
		diagnostics: make([]Diagnostic, 0),
	}
}

// Add menambahkan diagnostik ke reporter.
func (r *Reporter) Add(severity DiagnosticSeverity, pos token.Position, message string) {
	r.diagnostics = append(r.diagnostics, Diagnostic{
		Severity: severity,
		Message:  message,
		Position: pos,
	})
}

// AddError menambahkan kesalahan kompilasi.
func (r *Reporter) AddError(pos token.Position, message string) {
	r.Add(SeverityError, pos, message)
}

// AddErrorWithSuggestion menambahkan kesalahan dengan petunjuk perbaikan (saran tipo).
func (r *Reporter) AddErrorWithSuggestion(pos token.Position, message, suggestion string) {
	r.diagnostics = append(r.diagnostics, Diagnostic{
		Severity:   SeverityError,
		Message:    message,
		Position:   pos,
		Suggestion: suggestion,
	})
}

// AddWarning menambahkan peringatan kompilasi.
func (r *Reporter) AddWarning(pos token.Position, message string) {
	r.Add(SeverityWarning, pos, message)
}

// HasErrors memeriksa apakah terdapat kesalahan dalam proses kompilasi.
func (r *Reporter) HasErrors() bool {
	for _, d := range r.diagnostics {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

// Diagnostics mengembalikan daftar semua diagnostik.
func (r *Reporter) Diagnostics() []Diagnostic {
	return r.diagnostics
}

// FormatAll mencetak semua diagnostik dengan visualisasi potongan baris kode.
func (r *Reporter) FormatAll() string {
	if len(r.diagnostics) == 0 {
		return ""
	}

	var sb strings.Builder
	for _, d := range r.diagnostics {
		sb.WriteString(d.String())
		sb.WriteString("\n")

		lineIdx := d.Position.Line - 1
		if lineIdx >= 0 && lineIdx < len(r.sourceLines) {
			srcLine := r.sourceLines[lineIdx]
			sb.WriteString(fmt.Sprintf("%5d | %s\n", d.Position.Line, srcLine))

			// Buat pointer ^ di posisi kolom
			col := d.Position.Column
			if col < 1 {
				col = 1
			}
			pointer := strings.Repeat(" ", col-1) + "^"
			sb.WriteString(fmt.Sprintf("      | %s\n", pointer))
			if d.Suggestion != "" {
				sb.WriteString(fmt.Sprintf("      = Bantuan: Apakah maksud Anda '%s'?\n", d.Suggestion))
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// SuggestKeyword mengecek apakah kata mendekati salah satu kata kunci resmi Garudaku.
func SuggestKeyword(word string) string {
	keywords := []string{
		"tetapkan", "konstan", "fungsi", "jika", "selain", "selama",
		"untuk", "kembalikan", "berhenti", "lanjutkan", "tampilkan",
		"gunakan", "kelas", "coba", "tangkap", "akhirnya", "lempar",
		"jalankan", "tunda", "pilihan", "cocokkan", "dengan", "benar", "salah", "kosong",
	}
	minDist := 3
	best := ""
	for _, kw := range keywords {
		d := Levenshtein(word, kw)
		if d < minDist {
			minDist = d
			best = kw
		}
	}
	return best
}

// Levenshtein menghitung jarak edit antara dua string.
func Levenshtein(a, b string) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	dp := make([][]int, la+1)
	for i := range dp {
		dp[i] = make([]int, lb+1)
		dp[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		dp[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			min := dp[i-1][j] + 1
			if dp[i][j-1]+1 < min {
				min = dp[i][j-1] + 1
			}
			if dp[i-1][j-1]+cost < min {
				min = dp[i-1][j-1] + cost
			}
			dp[i][j] = min
		}
	}
	return dp[la][lb]
}

