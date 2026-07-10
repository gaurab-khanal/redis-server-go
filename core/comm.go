package core

import (
	"io"

	"golang.org/x/sys/unix"
)

type FDComm struct {
	Fd int
}

func (f FDComm) Write(b []byte) (int, error) {
	return unix.Write(f.Fd, b)
}

func (f FDComm) Read(b []byte) (int, error) {
	n, err := unix.Read(f.Fd, b)
	if err == nil && n == 0 {
		return n, io.EOF
	}
	return n, err
}
