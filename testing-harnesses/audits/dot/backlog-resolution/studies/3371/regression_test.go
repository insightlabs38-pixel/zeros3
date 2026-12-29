package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeVDI3371(t *testing.T) {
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
			Virtual                 int64
			WireBytes               int64 `json:"wire_bytes"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3369/out/result.json")
	must(e)
	must(json.Unmarshal(b, &o))
	base := "/workspace/scratch/59970b1bf780/zs-qemu-normal3368"
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-qemu-images3364/guest.raw")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	local := imgLocal{s}
	var fixed []byte
	for _, m := range o.Receipts {
		if m.Format != "vdi" {
			continue
		}
		p := filepath.Join(base, m.File)
		source, e := os.ReadFile(p)
		must(e)
		if int64(len(source)) != m.WireBytes || fmt.Sprintf("%x", sha256.Sum256(source)) != m.SHA || fmt.Sprintf("%x", sha256.Sum256(raw)) != m.LogicalSHA {
			t.Fatal("actual producer pin", m.Name)
		}
		format := ""
		if m.Name == "vdi-dynamic" {
			if _, done, e := imgOpenStates(p, "vdi", false, false); e == nil {
				done()
				t.Fatal("actual unspecified VDI accepted strict")
			}
			format = "vdi-zero"
		} else {
			fixed = source
		}
		st, done, e := imgOpenStates(p, format, false, true)
		must(e)
		if len(st) != 1 || st[0].size != m.Virtual {
			t.Fatal("actual VDI state geometry")
		}
		h := sha256.New()
		buf, zero := make([]byte, 1<<20), make([]byte, 1<<20)
		must(st[0].walk(0, st[0].size, func(x imgExt) error {
			for at := int64(0); at < x.n; {
				n := min(int64(len(buf)), x.n-at)
				if x.kind == volData {
					if e := x.file.read(buf[:n], x.host+at); e != nil {
						return e
					}
					h.Write(buf[:n])
				} else {
					h.Write(zero[:n])
				}
				at += n
			}
			return nil
		}))
		if fmt.Sprintf("%x", h.Sum(nil)) != m.LogicalSHA {
			t.Fatal("actual VDI logical source")
		}
		t.Logf("actual %s format=%s normalized=%d virtual=%d host=%d", m.Name, st[0].file.format(), st[0].file.virtual.normalized, m.Virtual, m.WireBytes)
		done()
		r, e := imgCapture(local, p, ImageCapture{Format: format, Original: true, Verify: true})
		must(e)
		if len(r.States) != 1 || len(r.Originals) != 1 {
			t.Fatal("actual VDI capture")
		}
		orig := r.Originals[0]
		tmp, e := os.CreateTemp(t.TempDir(), "vdi-original")
		must(e)
		note, e := imgRestoreOriginal(local, orig.Volume, orig.Generation, tmp)
		must(e)
		_, e = tmp.Seek(0, 0)
		must(e)
		h = sha256.New()
		_, e = io.Copy(h, tmp)
		must(e)
		must(tmp.Close())
		if fmt.Sprintf("%x", h.Sum(nil)) != m.SHA || !strings.EqualFold(note.SHA256, m.SHA) {
			t.Fatal("actual VDI original")
		}
		t.Logf("actual %s verified and exact original restored", m.Name)
	}
	if len(fixed) == 0 {
		t.Fatal("missing fixed VDI")
	}
	mapOff := int(binary.LittleEndian.Uint32(fixed[340:]))
	block := int64(binary.LittleEndian.Uint32(fixed[376:]))
	write := func(b []byte) string {
		p := filepath.Join(t.TempDir(), "controlled.vdi")
		must(os.WriteFile(p, b, 0600))
		return p
	}
	discard := append([]byte(nil), fixed...)
	binary.LittleEndian.PutUint32(discard[mapOff:], 0xfffffffe)
	p := write(discard)
	st, done, e := imgOpenStates(p, "vdi", false, false)
	must(e)
	var got bytes.Buffer
	must(st[0].walk(0, block, func(x imgExt) error {
		if x.kind == volData {
			return fmt.Errorf("discarded block data")
		}
		got.Write(make([]byte, x.n))
		return nil
	}))
	if int64(got.Len()) != block || !volIsZeroAny(got.Bytes()) {
		t.Fatal("defined discard zero")
	}
	done()
	for _, bad := range []func([]byte){func(b []byte) { binary.LittleEndian.PutUint32(b[mapOff+4:], binary.LittleEndian.Uint32(b[mapOff:])) }, func(b []byte) { b[424] = 1 }, func(b []byte) { binary.LittleEndian.PutUint32(b[68:], 0x10002) }} {
		x := append([]byte(nil), fixed...)
		bad(x)
		p := write(x)
		if _, done, e = imgOpenStates(p, "vdi", false, false); e == nil {
			done()
			t.Fatal("bad VDI geometry/parent/version")
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
