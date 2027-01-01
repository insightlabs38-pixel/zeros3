package main

import (
	"crypto/sha256"
	"fmt"
	"io"
)

func (h *FileTreeFile) finishStock5022(want string, a FileTreeAttr) error {
	if want != "" {
		sum, err := decodeHexSHA256(want)
		if err != nil {
			return ftErr("write", h.name, fmt.Errorf("%w: sha256: %v", errCompose, err))
		}
		i, err := h.Stat()
		if err != nil {
			return err
		}
		x := sha256.New()
		if _, err := io.CopyBuffer(struct{ io.Writer }{x}, struct{ io.Reader }{io.NewSectionReader(h, 0, i.Size)}, make([]byte, 1<<20)); err != nil {
			return err
		}
		if got := x.Sum(nil); [32]byte(got) != sum {
			return ftErr("write", h.name, fmt.Errorf("%w: %d bytes with SHA-256 %x", errComposeSum, i.Size, got))
		}
	}
	if a == (FileTreeAttr{}) {
		return nil
	}
	return h.with(true, "setattr", func() error { return h.t.setAttr(h.f.ino, a) })
}
