package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeVHDImage3362(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780/zs-vhd3360"
	raw, e := os.ReadFile(filepath.Join(base, "ext2.raw"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80" {
		t.Fatal("actual raw pin")
	}
	var mf struct {
		Results []struct {
			File, SHA  string
			LogicalSHA string `json:"logical_sha"`
			Geometry   struct{ Virtual int64 }
			Controlled bool
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3361/out/result.json")
	must(e)
	must(json.Unmarshal(b, &mf))
	if len(mf.Results) != 3 {
		t.Fatal("actual VHD source manifest")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	local := imgLocal{s}
	for _, m := range mf.Results {
		p := filepath.Join(base, m.File)
		source, e := os.ReadFile(p)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(source)) != m.SHA {
			t.Fatal("actual physical source pin")
		}
		want := make([]byte, m.Geometry.Virtual)
		copy(want, raw)
		if fmt.Sprintf("%x", sha256.Sum256(want)) != m.LogicalSHA {
			t.Fatal("actual independent guest geometry")
		}
		states, done, e := imgOpenStates(p, "", false, true)
		must(e)
		if len(states) != 1 || states[0].size != int64(len(want)) {
			t.Fatal("actual virtual state geometry")
		}
		st := states[0]
		out := make([]byte, len(want))
		must(st.walk(0, st.size, func(x imgExt) error {
			if x.kind == volData {
				return x.file.read(out[x.off:x.off+x.n], x.host)
			}
			return nil
		}))
		if !bytes.Equal(out, want) {
			t.Fatal("actual native logical walk", m.File)
		}
		partial := make([]byte, 1031)
		must(st.walk(511, 1542, func(x imgExt) error {
			if x.kind == volData {
				return x.file.read(partial[x.off-511:x.off-511+x.n], x.host)
			}
			return nil
		}))
		if !bytes.Equal(partial, want[511:1542]) {
			t.Fatal("partial unaligned guest range")
		}
		id := st.id
		format := st.file.format()
		done()
		cap, e := imgCapture(local, p, ImageCapture{Original: true, Verify: true})
		must(e)
		if len(cap.States) != 1 || cap.States[0].Note.State != id || cap.States[0].Note.Format != format || len(cap.Originals) != 1 {
			t.Fatal("actual native capture", m.File, cap)
		}
		d, e := local.reader(cap.Volume, cap.States[0].Generation)
		must(e)
		got := make([]byte, len(want))
		for at := 0; at < len(got); {
			n := min(1<<20, len(got)-at)
			_, e = d.ReadAt(got[at:at+n], int64(at))
			must(e)
			at += n
		}
		must(d.Close())
		if !bytes.Equal(got, want) {
			t.Fatal("native volume guest replay", m.File)
		}
		orig := cap.Originals[0]
		f, e := os.CreateTemp(t.TempDir(), "image-original")
		must(e)
		note, e := imgRestoreOriginal(local, orig.Volume, orig.Generation, f)
		must(e)
		must(f.Close())
		wire, e := os.ReadFile(f.Name())
		must(e)
		if !bytes.Equal(wire, source) || note.SHA256 != m.SHA {
			t.Fatal("exact native original image restore", m.File)
		}
		check, e := imgVerify(local, cap.Volume, p, "", false)
		must(e)
		if len(check) == 0 {
			t.Fatal("native captured image verification")
		}
		t.Logf("actual %s host=%d guest=%d format=%s state=%s guest sha=%s original exact", m.File, len(source), len(want), format, id, m.LogicalSHA)
	}
	// Genuine public VHDX geometry; controlled metadata and payload changes.
	source, e := os.ReadFile(filepath.Join(base, "ext2.vhdx"))
	must(e)
	write := func(name string, b []byte) string {
		p := filepath.Join(t.TempDir(), name)
		must(os.WriteFile(p, b, 0600))
		return p
	}
	for _, offs := range [][]int{{131072 + 10}, {196608 + 10}} {
		b := append([]byte(nil), source...)
		for _, o := range offs {
			b[o] ^= 1
		}
		p := write("redundant.vhdx", b)
		st, done, e := imgOpenStates(p, "vhdx", false, false)
		must(e)
		if len(st) != 1 || st[0].size != int64(len(raw)) {
			t.Fatal("valid redundant copy")
		}
		done()
	}
	for _, offs := range [][]int{{65536 + 10, 131072 + 10}, {196608 + 10, 262144 + 10}} {
		b := append([]byte(nil), source...)
		for _, o := range offs {
			b[o] ^= 1
		}
		p := write("broken.vhdx", b)
		if _, done, e := imgOpenStates(p, "vhdx", false, false); e == nil {
			done()
			t.Fatal("both corrupted copies accepted")
		}
	}
	undef := append([]byte(nil), source...)
	binary.LittleEndian.PutUint64(undef[2<<20:], 0)
	p := write("undefined.vhdx", undef)
	if _, done, e := imgOpenStates(p, "vhdx", false, false); e == nil {
		done()
		t.Fatal("undefined content silently accepted")
	}
	st, done, e := imgOpenStates(p, "vhdx-zero", false, false)
	must(e)
	var data int64
	must(st[0].walk(0, st[0].size, func(x imgExt) error {
		if x.kind == volData {
			data += x.n
		}
		return nil
	}))
	if data != 0 || st[0].file.virtual.normalized != int64(len(raw)) || st[0].file.format() != "vhdx-zero" {
		t.Fatal("explicit undefined zero policy")
	}
	done()
	active := append([]byte(nil), source...)
	for _, off := range []int{65536, 131072} {
		h := active[off : off+4096]
		h[48] = 1
		clear(h[4:8])
		binary.LittleEndian.PutUint32(h[4:], crc32.Checksum(h, imgVHDXCRC))
	}
	p = write("active-log.vhdx", active)
	if _, done, e := imgOpenStates(p, "vhdx", false, false); e == nil {
		done()
		t.Fatal("active journal accepted")
	}
	p = write("same-mtime.vhdx", source)
	states, done, e := imgOpenStates(p, "vhdx", false, false)
	must(e)
	old := states[0].id
	done()
	info, e := os.Stat(p)
	must(e)
	f, e := os.OpenFile(p, os.O_WRONLY, 0600)
	must(e)
	o := int64(8<<20) + 1024
	_, e = f.WriteAt([]byte{source[o] ^ 1}, o)
	must(e)
	must(f.Close())
	must(os.Chtimes(p, info.ModTime(), info.ModTime()))
	states, done, e = imgOpenStates(p, "vhdx", false, false)
	must(e)
	if states[0].id == old {
		t.Fatal("changed active data with same mtime reused identity")
	}
	done()
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
