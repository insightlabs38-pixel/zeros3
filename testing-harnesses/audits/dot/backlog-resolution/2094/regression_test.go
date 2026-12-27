package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type countedAt2094 struct {
	r            io.ReaderAt
	bytes, calls int64
}

func (c *countedAt2094) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.bytes += int64(n)
	c.calls++
	return n, e
}
func cpu2094() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogBoundedTarRetention2094(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2088"
	var fix struct {
		IDs      []string `json:"ids"`
		Fixtures map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	b, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	must(json.Unmarshal(b, &fix))
	type input struct {
		name, path string
		real       bool
	}
	cases := []input{{"real-sorted", filepath.Join(dir, "real.tar"), true}, {"real-reordered", filepath.Join(dir, "real-reordered.tar"), true}}
	for _, partial := range []bool{false, true} {
		f, e := os.Create(filepath.Join(t.TempDir(), "large.tar"))
		must(e)
		tw := tar.NewWriter(f)
		for i, name := range []string{"z", "a"} {
			size := 16 << 20
			if partial && i == 1 {
				size = 128 << 10
			}
			must(tw.WriteHeader(&tar.Header{Name: "large." + name, Mode: 0644, Size: int64(size), Typeflag: tar.TypeReg}))
			raw := bytes.Repeat([]byte(name), 32<<10)
			for j := 0; j < size/len(raw); j++ {
				_, e := tw.Write(raw)
				must(e)
			}
		}
		must(tw.Close())
		must(f.Close())
		cases = append(cases, input{fmt.Sprintf("large-partial-%t", partial), f.Name(), false})
	}
	for _, q := range cases {
		t.Run(q.name, func(t *testing.T) {
			var oracle []byte
			var digest string
			var pureBytes, boundedBytes int64
			for pair := 0; pair < 4; pair++ {
				for step := 0; step < 3; step++ {
					mode := (pair + step) % 3
					f, e := os.Open(q.path)
					must(e)
					st, e := f.Stat()
					must(e)
					at := &countedAt2094{r: f}
					it := &cpItem{Path: "dataset.tar", Size: st.Size()}
					h := sha256.New()
					src := io.TeeReader(io.NewSectionReader(at, 0, it.Size), h)
					runtime.GC()
					var m, n runtime.MemStats
					runtime.ReadMemStats(&m)
					start, ct := time.Now(), cpu2094()
					var rec []*cpRec
					switch mode {
					case 0:
						rec, e = cpIndexTar(it, src)
					case 1:
						rec, e = pureCPIndexTar2094(it, at, src)
					case 2:
						rec, e = cpIndexTarStream(it, at, src)
					}
					must(e)
					_, e = io.Copy(io.Discard, src)
					must(e)
					it.SHA256 = hex.EncodeToString(h.Sum(nil))
					wall, cpu := time.Since(start), cpu2094()-ct
					runtime.ReadMemStats(&n)
					must(f.Close())
					out := cpEncodePage(rec)
					if oracle == nil {
						oracle = bytes.Clone(out)
						digest = it.SHA256
					}
					if !bytes.Equal(out, oracle) || it.SHA256 != digest {
						t.Fatal("exact canonical record/item identity")
					}
					if q.real {
						name := filepath.Base(q.path)
						if digest != fix.Fixtures[name].SHA256 || len(rec) != len(fix.IDs) {
							t.Fatal("actual upstream identity")
						}
						for j, r := range rec {
							if hex.EncodeToString(r.id[:]) != fix.IDs[j] {
								t.Fatal("independent Python sample")
							}
						}
					}
					if mode == 0 && at.bytes != it.Size {
						t.Fatal("baseline source complete")
					}
					if mode == 1 {
						pureBytes = at.bytes
					}
					if mode == 2 {
						boundedBytes = at.bytes
					}
					t.Logf("actual %s pair=%d mode=%d logical=%d read-bytes=%d calls=%d cpu=%d wall=%d alloc=%d", q.name, pair, mode, it.Size, at.bytes, at.calls, cpu, wall.Nanoseconds(), n.TotalAlloc-m.TotalAlloc)
				}
			}
			st, e := os.Stat(q.path)
			must(e)
			if q.real && boundedBytes != st.Size() {
				t.Fatal("bounded small groups should not reread")
			}
			if q.name == "real-reordered" && pureBytes <= boundedBytes {
				t.Fatal("actual reordered cost")
			}
			if q.name == "large-partial-true" && pureBytes-boundedBytes != 128<<10 {
				t.Fatal("only retained actual small member should avoid reread", pureBytes, boundedBytes)
			}
		})
	}
}
