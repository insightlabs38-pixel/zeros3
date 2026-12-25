package extentpool

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type trace982 struct {
	id, born, last int
	n, physical    int64
}
type extent982 struct {
	ID              int
	Off, Len, Alloc int64
	SHA             [32]byte
}
type root982 struct {
	Epoch int
	Live  []extent982
}
type sealed982 struct {
	Body json.RawMessage
	SHA  [32]byte
}

func round982(n int64) int64 { return (n + 4095) / 4096 * 4096 }
func load982(t *testing.T, path string, drift bool, target int) []trace982 {
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var out []trace982
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) != 9 {
			t.Fatal("trace fields")
		}
		if !strings.HasSuffix(p[0], "/"+strconv.FormatBool(drift)) || p[1] != "adaptive" || p[2] != strconv.Itoa(target) {
			continue
		}
		vals := make([]int64, 6)
		for i := range vals {
			v, e := strconv.ParseInt(p[i+3], 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			vals[i] = v
		}
		out = append(out, trace982{int(vals[0]), int(vals[1]), int(vals[2]), vals[3], vals[4]})
	}
	if sc.Err() != nil || len(out) == 0 {
		t.Fatal("trace", sc.Err())
	}
	return out
}
func syncDir982(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
func writeRoot982(dir string, r root982) error {
	body, e := json.Marshal(r)
	if e != nil {
		return e
	}
	p, e := json.Marshal(sealed982{body, sha256.Sum256(body)})
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, "root-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(p); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = os.Rename(f.Name(), filepath.Join(dir, "root.json")); e != nil {
		return e
	}
	return syncDir982(dir)
}
func readRoot982(dir string) (root982, error) {
	var r root982
	var v sealed982
	b, e := os.ReadFile(filepath.Join(dir, "root.json"))
	if e != nil {
		return r, e
	}
	if e = json.Unmarshal(b, &v); e != nil {
		return r, e
	}
	if sha256.Sum256(v.Body) != v.SHA {
		return r, fmt.Errorf("root digest mismatch")
	}
	e = json.Unmarshal(v.Body, &r)
	return r, e
}
func blocks982(t *testing.T, f *os.File) int64 {
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}
func TestExtentPool982(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_982_ROOT")
	if w == "" {
		t.Fatal("explicit scratch root required")
	}
	input, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(input) == 0 {
		t.Fatal(e)
	}
	// Only this independent test-owned file is ever changed. The modeled
	// lengths came from actual native pack geometry, not native pack bytes.
	for _, drift := range []bool{false, true} {
		for _, target := range []int{64 << 10, 256 << 10} {
			t.Run(fmt.Sprintf("%t/%d", drift, target), func(t *testing.T) {
				rows := load982(t, filepath.Join(w, "extentpool982-study/actual-pack-geometry.tsv"), drift, target)
				dir := t.TempDir()
				path := filepath.Join(dir, "disposable-segments.data")
				f, e := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { f.Close() }()
				all := map[int]extent982{}
				retired := map[int]bool{}
				var end, allocEpoch, baselineEpoch int64
				for epoch := 0; epoch <= 20; epoch++ {
					at := time.Now()
					var newBytes int64
					for _, r := range rows {
						if r.born != epoch {
							continue
						}
						n := r.n
						off := end
						alloc := round982(n)
						end += alloc
						b := make([]byte, n)
						start := (r.id * 7919) % len(input)
						for i := range b {
							b[i] = input[(start+i)%len(input)]
						}
						if n, e := f.WriteAt(b, off); e != nil || n != len(b) {
							t.Fatal("ordinary own scratch write", n, e)
						}
						all[r.id] = extent982{r.id, off, r.n, alloc, sha256.Sum256(b)}
						newBytes += r.n
					}
					if e = f.Truncate(end); e != nil {
						t.Fatal(e)
					}
					if e = f.Sync(); e != nil {
						t.Fatal(e)
					}
					root := root982{Epoch: epoch}
					var expected, baseline int64
					for _, r := range rows {
						if r.born <= epoch && epoch <= r.last {
							v := all[r.id]
							root.Live = append(root.Live, v)
							expected += v.Alloc
							baseline += r.physical
						}
					}
					if e = writeRoot982(dir, root); e != nil {
						t.Fatal(e)
					}
					// Offline verified trace end times, not an online retirement decision.
					var punched int64
					for _, r := range rows {
						if r.born > epoch || r.last >= epoch || retired[r.id] {
							continue
						}
						v := all[r.id]
						// Release exact aligned dead extent in the disposable test file.
						if e = syscall.Fallocate(int(f.Fd()), 3, v.Off, v.Alloc); e != nil {
							t.Fatalf("owned scratch sparse extent unsupported: %v", e)
						}
						punched += v.Alloc
						retired[r.id] = true
					}
					if e = f.Sync(); e != nil {
						t.Fatal(e)
					}
					allocated := blocks982(t, f)
					allocEpoch += allocated
					baselineEpoch += baseline
					if e = f.Close(); e != nil {
						t.Fatal(e)
					}
					f, e = os.OpenFile(path, os.O_RDWR, 0600)
					if e != nil {
						t.Fatal(e)
					}
					persisted, e := readRoot982(dir)
					if e != nil || persisted.Epoch != epoch || len(persisted.Live) != len(root.Live) {
						t.Fatal("root reopen", e)
					}
					for i, v := range persisted.Live {
						if v != root.Live[i] || v.Off < 0 || v.Len < 0 || v.Off+v.Len > end {
							t.Fatal("exact descriptor")
						}
						h := sha256.New()
						if n, e := io.Copy(h, io.NewSectionReader(f, v.Off, v.Len)); e != nil || n != v.Len || [32]byte(h.Sum(nil)) != v.SHA {
							t.Fatal("verified live original", v.ID, e)
						}
					}
					rootStat, e := os.Stat(filepath.Join(dir, "root.json"))
					if e != nil {
						t.Fatal(e)
					}
					t.Logf("pool982 drift=%t target=%d epoch=%d live=%d appended=%d punched=%d logical=%d physical=%d expectedlive=%d native_independent=%d descriptor=%d wall=%s", drift, target, epoch, len(root.Live), newBytes, punched, end, allocated, expected, baseline, rootStat.Size(), time.Since(at))
				}
				t.Logf("pool982 total drift=%t target=%d segments=%d native_byte_epochs=%d pool_byte_epochs=%d", drift, target, len(rows), baselineEpoch, allocEpoch)
			})
		}
	}
}
