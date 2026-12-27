package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

type layerResult2224 struct {
	digests   map[[32]byte]int
	fileBytes int64
	files     int
	tarSHA    [32]byte
	tarBytes  int64
}

func scanLayer2224(r io.Reader) (out layerResult2224, e error) {
	h := sha256.New()
	rr := io.TeeReader(r, h)
	tr := tar.NewReader(rr)
	out.digests = map[[32]byte]int{}
	for {
		f, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return out, e
		}
		if f.Typeflag != tar.TypeReg || f.Size == 0 {
			continue
		}
		x := sha256.New()
		n, e := io.Copy(x, tr)
		if e != nil || n != f.Size {
			return out, fmt.Errorf("tar regular file: %s: %v", f.Name, e)
		}
		out.files++
		out.fileBytes += n
		out.digests[[32]byte(x.Sum(nil))]++
	}
	if _, e = io.Copy(io.Discard, rr); e != nil {
		return out, e
	}
	out.tarSHA = [32]byte(h.Sum(nil))
	return out, nil
}
func scanCompressedLayer2224(r io.Reader) (out layerResult2224, e error) {
	pr, pw := io.Pipe()
	done := make(chan struct {
		stat repZSPlainStats
		err  error
	}, 1)
	go func() {
		st, e := repZSDecodePlain(r, pw, repZstdLimits())
		pw.CloseWithError(e)
		done <- struct {
			stat repZSPlainStats
			err  error
		}{st, e}
	}()
	out, e = scanLayer2224(pr)
	pr.CloseWithError(e)
	d := <-done
	if e != nil {
		return out, e
	}
	if d.err != nil {
		return out, d.err
	}
	out.tarBytes = d.stat.written
	return out, nil
}
func TestBacklogOCIProvenanceZstd2224(t *testing.T) {
	base := "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	raw, e := os.ReadFile(base + ".tar")
	if e != nil {
		t.Fatal(e)
	}
	z, e := os.ReadFile(base + ".zst")
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	want, e := scanLayer2224(bytes.NewReader(raw))
	if e != nil {
		t.Fatal(e)
	}
	baseTime := time.Since(start)
	want.tarBytes = int64(len(raw))
	start = time.Now()
	got, e := scanCompressedLayer2224(bytes.NewReader(z))
	if e != nil {
		t.Fatal(e)
	}
	elapsed := time.Since(start)
	if !reflect.DeepEqual(want, got) || got.tarSHA != sha256.Sum256(raw) {
		t.Fatal("full actual layer proof", want.files, got.files, want.tarSHA, got.tarSHA)
	}
	for _, cut := range []int{len(z) - 1, len(z) / 2} {
		if _, e = scanCompressedLayer2224(bytes.NewReader(z[:cut])); e == nil {
			t.Fatal("truncated stream accepted", cut)
		}
	}
	// The final byte is not assumed to be a checksum: corruption must either
	// refuse or produce a different exact tar digest (test fixture format).
	bad := bytes.Clone(z)
	bad[len(bad)-1] ^= 1
	if v, e := scanCompressedLayer2224(bytes.NewReader(bad)); e == nil && v.tarSHA == want.tarSHA {
		t.Fatal("mutated stream accepted as original")
	}
	t.Logf("actual stored zstd=%d tar=%d regular files=%d bytes=%d unique=%d exact tar=%x raw=%s stream=%s", len(z), len(raw), got.files, got.fileBytes, len(got.digests), got.tarSHA, baseTime, elapsed)
}
