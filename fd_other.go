// File: "fd_other.go"

//go:build !unix

package cdialog

// prepareInputFD на не-Unix платформах не поддерживается.
func prepareInputFD(fd int) func() { return nil }

// EOF: "fd_other.go"
