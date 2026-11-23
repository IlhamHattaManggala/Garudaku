package token

import "fmt"

// Position merepresentasikan lokasi token atau karakter dalam berkas sumber.
type Position struct {
	Filename string
	Line     int // 1-based line number
	Column   int // 1-based column number
	Offset   int // 0-based byte offset
}

// String mengembalikan format lokasi yang mudah dibaca: berkas:baris:kolom
func (p Position) String() string {
	if p.Filename != "" {
		return fmt.Sprintf("%s:%d:%d", p.Filename, p.Line, p.Column)
	}
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

// IsValid memeriksa apakah posisi valid.
func (p Position) IsValid() bool {
	return p.Line > 0 && p.Column > 0
}

