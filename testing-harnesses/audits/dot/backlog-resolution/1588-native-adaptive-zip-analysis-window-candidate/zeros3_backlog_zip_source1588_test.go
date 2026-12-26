package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type sourceProbe1588 struct {
	data         []byte
	calls, bytes int
	max          int
}

func (r *sourceProbe1588) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	if r.max > 0 && len(p) > r.max {
		return 0, io.ErrUnexpectedEOF
	}
	n, e := bytes.NewReader(r.data).ReadAt(p, off)
	r.bytes += n
	return n, e
}
func TestBacklogZipAnalysisWindow1588(t *testing.T) {
	data := bytes.Repeat([]byte("genuine exact test bytes"), 1<<16)
	for _, cap := range []int{0, 4096} {
		source := &sourceProbe1588{data: data, max: cap}
		r := &zipAnalysisAt{src: source, size: int64(len(data))}
		for i := 0; i < 1000; i++ {
			off := int64(i * 37)
			p := make([]byte, 17)
			n, e := r.ReadAt(p, off)
			if e != nil || n != len(p) || !bytes.Equal(p, data[off:off+17]) {
				t.Fatal("exact gapped and fallback", i, e)
			}
		}
		if cap == 0 && source.calls > 4 {
			t.Fatal("dense gapped window not effective", source.calls)
		}
		if cap != 0 && source.calls <= 1000 {
			t.Fatal("speculation failure fallback not exercised")
		}
	}
	source := &sourceProbe1588{data: data}
	r := &zipAnalysisAt{src: source, size: int64(len(data))}
	for i := 0; i < 4; i++ {
		p := make([]byte, 32<<10)
		n, e := r.ReadAt(p, int64(i)*int64(len(p)))
		if e != nil || n != len(p) {
			t.Fatal(e)
		}
	}
	if source.calls != 4 || source.bytes != 4*(32<<10) {
		t.Fatal("contiguous unchanged", source.calls, source.bytes)
	}
}
func mixedZip1588(t *testing.T, stored int) []byte {
	toolnames := []string{filepath.Join(runtime.GOROOT(), "bin", "go"), filepath.Join(runtime.GOROOT(), "bin", "gofmt"), filepath.Join(runtime.GOROOT(), "pkg", "tool", "linux_amd64", "compile")}
	var src bytes.Buffer
	for _, p := range toolnames {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		src.Write(b)
	}
	raw := make([]byte, stored)
	for i := 0; i < len(raw); {
		i += copy(raw[i:], src.Bytes())
	}
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, e := w.CreateHeader(&zip.FileHeader{Name: "native-tool-bytes.bin", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(raw); e != nil {
		t.Fatal(e)
	}
	p, e := os.ReadFile("/tmp/zs-base195/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	f, e = w.CreateHeader(&zip.FileHeader{Name: "zeros3.go", Method: zip.Deflate})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(p); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func nativeZipWindow1588(t *testing.T, label string, raw []byte, rootHex, canonHex string) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PutObject("b", "original", raw, "application/zip", nil); e != nil {
		t.Fatal(e)
	}
	_, m, e := s.HeadObject("b", "original")
	if e != nil {
		t.Fatal(e)
	}
	canon := &repCanon{}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	st := time.Now()
	root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
	dt := time.Since(st)
	runtime.ReadMemStats(&b)
	if e != nil || canon.File == nil || fmt.Sprintf("%x", root.Rep) != rootHex || fmt.Sprintf("%x", canon.SHA) != canonHex {
		t.Fatal("actual exact native identity", label, e)
	}
	t.Logf("zip1588 phase=construct label=%s bytes=%d root=%x canon=%x allocated=%d ns=%d", label, len(raw), root.Rep, canon.SHA, b.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
	runtime.GC()
	runtime.ReadMemStats(&a)
	st = time.Now()
	r, e := s.canonInflate(m, canon.SHA, canon.Size, canon.zip)
	dt = time.Since(st)
	runtime.ReadMemStats(&b)
	if e != nil {
		t.Fatal("exact native cache rebuild", e)
	}
	r.close()
	t.Logf("zip1588 phase=rebuild label=%s allocated=%d ns=%d", label, b.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
	src := s.newRepSource(root.Descs, nil)
	env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
		if id != canon.SHA || size != canon.Size {
			return nil, fmt.Errorf("wrong body")
		}
		return canon.File, nil
	}}
	n, sum, e := env.reconstruct(root.Rep, io.Discard)
	if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
		t.Fatal("complete original", e)
	}
	src.close()
	canon.close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	_, p, e := s.GetObject("b", "original")
	if e != nil || !bytes.Equal(p, raw) {
		t.Fatal("reopen exact", e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
	s.Close()
	os.RemoveAll(dir)
}
func TestBacklogNativeZipWindow1588(t *testing.T) {
	cases := []struct {
		count       int
		root, canon string
	}{{127, "b8258615c6b4fea760efdb05ac6e14c10074351731ef72505b9eae37995e2669", "2d0fe65f142c35e14f75fd38a204cad40e5b6557ea955740068e5451426a497a"}, {4096, "821b47bb9e3aebd2cec742a70fa03379e6512c47f2c6d07e2fa652a186391db0", "8e8be119fee32593f7f41aa2547bc870c5d3fe85b9c3f9954eff7d5cd8e22a40"}, {65534, "f0a2058b8ef11a5c0b1655cabac562db03b307c693a127547bff9d09940a8af4", "7dfdefbe31a7df9206ce65bfa34ce7061ee642491cccbe4cbdfbf272f6ecb588"}}
	if os.Getenv("ZEROS3_1588_RACE") == "1" {
		cases = cases[:2]
	}
	for _, c := range cases {
		d := os.Getenv("ZEROS3_1574_FIXTURES")
		if c.count == 65534 {
			d = os.Getenv("ZEROS3_1567_FIXTURES")
		}
		p, e := os.ReadFile(filepath.Join(d, fmt.Sprintf("count-%d.zip", c.count)))
		if e != nil {
			t.Fatal(e)
		}
		nativeZipWindow1588(t, fmt.Sprint(c.count), p, c.root, c.canon)
	}
	if os.Getenv("ZEROS3_1588_RACE") != "1" {
		nativeZipWindow1588(t, "mixed24MiB", mixedZip1588(t, 24<<20), "81fb6be3c1175b178c17a91407b21bce09ae50d733303450c84d88d56aeae31b", "3ac50b02c899f9e24d80afb8c3540949732fb5a247a00e5885bf965fa67adc46")
		nativeZipWindow1588(t, "mixed48MiB", mixedZip1588(t, 48<<20), "04f914aabbd91ab1634acd07221e16303c44b84885eaec5ccf9f99db843c3e40", "7e04f89eb38449473ee0473c446d5e5171f69c432003701596223796d6083d35")
	}
}
