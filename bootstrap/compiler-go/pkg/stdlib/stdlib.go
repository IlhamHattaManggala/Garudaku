package stdlib

import internalstdlib "garudaku/bootstrap/internal/stdlib"

// BuiltinFunction mengekspor tipe fungsi bawaan stdlib untuk target kompilasi Go.
type BuiltinFunction = internalstdlib.BuiltinFunction

// GetModule mengambil modul stdlib Garudaku berdasarkan nama.
func GetModule(name string) *internalstdlib.Module {
	return internalstdlib.GetModule(name)
}
