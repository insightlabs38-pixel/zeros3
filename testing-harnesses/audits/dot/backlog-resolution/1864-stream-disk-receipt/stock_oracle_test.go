package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
)

func (d *diskReceipt) stockWrite1864(path string) error {
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	b = fmt.Appendf(b, "\n%x\n", sha256.Sum256(b))
	return cmp.Or(writeFileDurable(filepath.Dir(path), path, b), syncDir(filepath.Dir(path)))
}
