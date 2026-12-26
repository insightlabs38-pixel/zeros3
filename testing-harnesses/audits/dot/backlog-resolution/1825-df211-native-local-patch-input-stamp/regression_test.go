package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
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
func TestBacklogNativeLocalPatchInputDrift1825(t *testing.T) {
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
	head, _, e := patchCreateFiles(t.Context(), nil, f, PatchOptions{Raw: true}, w)
	if w.err != nil || !w.changed {
		t.Fatal("no controlled write", w.err)
	}
	if e == nil || len(head) != 0 || !strings.Contains(e.Error(), "changed while making the patch") {
		t.Fatal("input drift not refused", e, len(head))
	}
	changed, e := os.ReadFile(target)
	ok(e)
	if bytes.Equal(body, changed) {
		t.Fatal("no actual modification")
	}
	t.Log("actual ordinary target drift refused without success header")
}

func TestBacklogNativeLocalBaseDriftAndStable1825(t *testing.T) {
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
	base, to := filepath.Join(dir, "base"), filepath.Join(dir, "to")
	ok(os.WriteFile(base, body, 0600))
	target := bytes.Clone(body)
	target[123] ^= 1
	ok(os.WriteFile(to, target, 0600))
	bf, e := os.Open(base)
	ok(e)
	defer bf.Close()
	tf, e := os.Open(to)
	ok(e)
	defer tf.Close()
	w := &patchDriftWriter1824{target: base}
	head, _, e := patchCreateFiles(t.Context(), bf, tf, PatchOptions{Raw: true}, w)
	if w.err != nil || !w.changed || e == nil || len(head) != 0 || !strings.Contains(e.Error(), "changed while making the patch") {
		t.Fatal("base drift not refused", e, w.err)
	}
	// With the now stable pair, exact native creation/apply succeeds.
	var out bytes.Buffer
	head, _, e = patchCreateFiles(t.Context(), bf, tf, PatchOptions{Raw: true}, &out)
	ok(e)
	raw := append(bytes.Clone(head), out.Bytes()...)
	p, e := openPatch(bytes.NewReader(raw), int64(len(raw)))
	ok(e)
	dest := filepath.Join(dir, "applied")
	_, e = patchApplyFile(p, bf, "", dest)
	ok(e)
	got, e := os.ReadFile(dest)
	ok(e)
	if !bytes.Equal(got, target) {
		t.Fatal("stable native pair differs")
	}
}
