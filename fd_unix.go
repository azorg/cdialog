// File: "fd_unix.go"

//go:build unix

package cdialog

import "syscall"

// prepareInputFD перенаправляет stdin на fd (--input-fd) и возвращает
// функцию восстановления.
func prepareInputFD(fd int) func() {
	if fd <= 0 || fd == 0 {
		return nil
	}
	saved, err := syscall.Dup(0)
	if err != nil {
		return nil
	}
	if err := syscall.Dup2(fd, 0); err != nil {
		_ = syscall.Close(saved)
		return nil
	}
	return func() {
		_ = syscall.Dup2(saved, 0)
		_ = syscall.Close(saved)
	}
}

// EOF: "fd_unix.go"
