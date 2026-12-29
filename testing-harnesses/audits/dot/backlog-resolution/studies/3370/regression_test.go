package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogQEMUImageHoldout3370(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var o struct {
		Receipts []struct {
			Name, File, Format, SHA string
			LogicalSHA              string `json:"logical_sha"`
			Virtual, WireBytes      int64
			Undefined               bool `json:"undefined_zero_policy"`
		}
	}
	// Explicit field tags for the independently produced normalized wire manifest.
	type fixture struct {
		Name, File, Format, SHA string
		LogicalSHA              string `json:"logical_sha"`
		Virtual                 int64
		WireBytes               int64 `json:"wire_bytes"`
		Undefined               bool  `json:"undefined_zero_policy"`
	}
	var ff struct{ Receipts []fixture }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3369/out/result.json")
	must(e)
	must(json.Unmarshal(b, &ff))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	local := imgLocal{s}
	base := "/workspace/scratch/59970b1bf780/zs-qemu-normal3368"
	for _, m := range ff.Receipts {
		if m.Format == "vdi" {
			continue
		}
		p := filepath.Join(base, m.File)
		f, e := os.Open(p)
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, f)
		must(e)
		must(f.Close())
		if n != m.WireBytes || fmt.Sprintf("%x", h.Sum(nil)) != m.SHA {
			t.Fatal("normalized producer pin", m.Name)
		}
		format := ""
		if m.Undefined {
			if _, done, e := imgOpenStates(p, "vhdx", false, false); e == nil {
				done()
				t.Fatal("undefined actual producer strict accepted")
			}
			format = "vhdx-zero"
		}
		st, done, e := imgOpenStates(p, format, false, true)
		must(e)
		if len(st) != 1 || st[0].size != m.Virtual {
			t.Fatal("actual QEMU virtual geometry", m.Name)
		}
		digest := sha256.New()
		buf := make([]byte, 1<<20)
		zero := make([]byte, 1<<20)
		var data int64
		must(st[0].walk(0, st[0].size, func(x imgExt) error {
			for at := int64(0); at < x.n; {
				n := min(int64(len(buf)), x.n-at)
				if x.kind == volData {
					if e := x.file.read(buf[:n], x.host+at); e != nil {
						return e
					}
					digest.Write(buf[:n])
					data += n
				} else {
					digest.Write(zero[:n])
				}
				at += n
			}
			return nil
		}))
		if fmt.Sprintf("%x", digest.Sum(nil)) != m.LogicalSHA {
			t.Fatal("actual independent logical SHA", m.Name)
		}
		done()
		t.Logf("actual QEMU %s wire=%d virtual=%d mapped-present=%d exact logical", m.Name, m.WireBytes, m.Virtual, data)
		if m.Name == "vhd-dynamic" || m.Name == "vhdx-dynamic-1m" {
			r, e := imgCapture(local, p, ImageCapture{Original: true, Verify: true})
			must(e)
			if len(r.States) != 1 || len(r.Originals) != 1 {
				t.Fatal("actual larger image native capture")
			}
			orig := r.Originals[0]
			tmp, e := os.CreateTemp(t.TempDir(), "original")
			must(e)
			note, e := imgRestoreOriginal(local, orig.Volume, orig.Generation, tmp)
			must(e)
			_, e = tmp.Seek(0, 0)
			must(e)
			h := sha256.New()
			_, e = io.Copy(h, tmp)
			must(e)
			must(tmp.Close())
			if fmt.Sprintf("%x", h.Sum(nil)) != m.SHA || !strings.EqualFold(note.SHA256, m.SHA) {
				t.Fatal("actual larger image original restore")
			}
			t.Logf("actual QEMU %s native original written=%d cloned=%d exact original and verified guest", m.Name, orig.Written, orig.Cloned)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
