package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type patchDriftWriter1824 struct {
	buf     bytes.Buffer
	target  string
	changed bool
	err     error
}

func (w *patchDriftWriter1824) Write(b []byte) (int, error) {
	if !w.changed {
		w.changed = true
		f, e := os.OpenFile(w.target, os.O_RDWR, 0)
		if e == nil {
			_, e = f.WriteAt(bytes.Repeat([]byte{0x9a}, 4096), 60<<20)
			if e == nil {
				e = f.Sync()
			}
			f.Close()
		}
		w.err = e
		if e != nil {
			return 0, e
		}
	}
	return w.buf.Write(b)
}
func TestBacklogNativeLocalPatchInputDrift1824(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	body := make([]byte, 64<<20)
	for off := 0; off < len(body); off += len(src) {
		copy(body[off:], src)
	}
	target := filepath.Join(dir, "target")
	ok(os.WriteFile(target, body, 0600))
	f, e := os.Open(target)
	ok(e)
	defer f.Close()
	w := &patchDriftWriter1824{target: target}
	head, info, e := patchCreateFiles(t.Context(), nil, f, PatchOptions{Raw: true}, w)
	ok(e)
	if w.err != nil || !w.changed {
		t.Fatal("did not perform actual controlled local write", w.err)
	}
	if info.SHA256 != fmt.Sprintf("%x", sha256.Sum256(body)) {
		t.Fatal("header did not bind initial target")
	}
	changed, e := os.ReadFile(target)
	ok(e)
	if bytes.Equal(body, changed) {
		t.Fatal("no actual input drift")
	}
	raw := append(bytes.Clone(head), w.buf.Bytes()...)
	p, e := openPatch(bytes.NewReader(raw), int64(len(raw)))
	ok(e)
	output := filepath.Join(dir, "output")
	if _, e = patchApplyFile(p, nil, "", output); e == nil {
		t.Fatal("stock patch unexpectedly still reconstructs initial target; fixture did not expose drift")
	}
	t.Logf("stock create returned success windows=%d bytes=%d with actual target changed after first output window, native apply rejects SHA: %v", info.Windows, len(raw), e)
	if _, e = os.Stat(output); !os.IsNotExist(e) {
		t.Fatal("invalid patch application published output", e)
	}
}
