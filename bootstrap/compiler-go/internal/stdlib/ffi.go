package stdlib

// initFFI mendaftarkan modul antarmuka fungsi asing (Foreign Function Interface / FFI).
func initFFI() {
	m := &Module{
		Name:    "ffi",
		Members: make(map[string]interface{}),
	}
	registerFFIPlatform(m)
	registerModule(m)
}
