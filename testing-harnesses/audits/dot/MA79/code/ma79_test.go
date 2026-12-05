package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma79Encodes atomic.Int64

type ma79Block struct {
	name, dtype string
	rows, cols  int64
	data        []byte
}

func ma79Slices(t testing.TB, label string, roles ...string) []ma79Block {
	t.Helper()
	home := os.Getenv("MA79_CORPUS")
	data, e := os.ReadFile(filepath.Join(home, label+".json"))
	if e != nil {
		t.Fatal(e)
	}
	var db struct {
		Slices []struct {
			Role, Name, Dtype, Cohort, File, SHA256 string
			Rows, Cols, N                           int64
		}
	}
	if e = json.Unmarshal(data, &db); e != nil {
		t.Fatal(e)
	}
	out := make([]ma79Block, 0, len(roles))
	for _, k := range roles {
		for _, v := range db.Slices {
			if v.Role != k || v.Cohort != "holdout" {
				continue
			}
			p, e := os.ReadFile(filepath.Join(home, v.File))
			x := sha256.Sum256(p)
			if e != nil || v.N != int64(len(p)) || hex.EncodeToString(x[:]) != v.SHA256 {
				t.Fatal("slice integrity", v.File, e)
			}
			out = append(out, ma79Block{v.Name, v.Dtype, v.Rows, v.Cols, p})
		}
	}
	if len(out) != len(roles) {
		t.Fatal("missing expected role", label, roles)
	}
	return out
}
func ma79ST(blocks []ma79Block) []byte {
	type header struct {
		DT      string   `json:"dtype"`
		Shape   [2]int64 `json:"shape"`
		Offsets [2]int64 `json:"data_offsets"`
	}
	m := map[string]header{}
	var n int64
	for _, b := range blocks {
		o := n
		n += int64(len(b.data))
		m[b.name] = header{b.dtype, [2]int64{b.rows, b.cols}, [2]int64{o, n}}
	}
	h, _ := json.Marshal(m)
	for len(h)%8 != 0 {
		h = append(h, ' ')
	}
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
	out = append(out, h...)
	for _, b := range blocks {
		out = append(out, b.data...)
	}
	return out
}
func ma79Put(s *Store, key string, d []byte) error {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(d), true, ingestOptions{size: int64(len(d)), overlapFlush: true})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func ma79Decoy(t testing.TB, b ma79Block, ordinal int) ma79Block {
	t.Helper()
	// Genuine weights, widened to an independent F32 half-row shape.
	// Same tensor name and at least the target byte length, but only
	// about half the logical elements; none can encode the target.
	const width = 2
	rows := b.rows/2 + int64(ordinal)
	step := int(b.cols) * width
	from := (ordinal % 5) * step
	vals := b.data[from : from+int(rows)*step]
	w := ncNumcoreWiden(vals, ncNumcoreDBF16)
	return ma79Block{b.name, "F32", rows, b.cols, w}
}
func ma79Find(t testing.TB, rep AuthReport, raw []byte) AuthPlan {
	t.Helper()
	id := fmt.Sprintf("%x", sha256.Sum256(raw))
	for _, p := range rep.Plans {
		if p.SHA == id {
			return p
		}
	}
	t.Fatal("target missing from plan", id)
	return AuthPlan{}
}
func ma79SignRead(t testing.TB, s *Store, key string, p []byte) {
	t.Helper()
	c := Credentials{AccessKeyID: "ma79-local", SecretAccessKey: "ma79-fixture"}
	server := NewServer(s, c, "us-east-1")
	for _, r := range [][2]int{{0, len(p)}, {0, min(4096, len(p))}, {len(p) / 3, min(len(p)/3+4096, len(p))}, {max(0, len(p)-4096), len(p)}} {
		q := httptest.NewRequest("GET", "/b/"+key, nil)
		status := http.StatusOK
		if r[0] != 0 || r[1] != len(p) {
			q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", r[0], r[1]-1))
			status = http.StatusPartialContent
		}
		if e := signSigV4Request(q, c, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
			t.Fatal(e)
		}
		o := httptest.NewRecorder()
		server.ServeHTTP(o, q)
		if o.Code != status || !bytes.Equal(o.Body.Bytes(), p[r[0]:r[1]]) {
			t.Fatal("signed recovered payload mismatch", r, o.Code, o.Body.Len())
		}
	}
}
func ma79Fixture(t testing.TB, spath, mode string, decoys int) (*Store, []byte, []byte) {
	t.Helper()
	label0, label1 := "rc", "rb"
	roles := []string{"attention0"}
	if mode == "wide-program" {
		label0, label1 = "oa", "ob"
		roles = []string{"attention", "delta", "embedding", "mlp"}
	}
	left, right := ma79Slices(t, label0, roles...), ma79Slices(t, label1, roles...)
	a, b := ma79ST(left), ma79ST(right)
	s, e := OpenStore(spath)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = ma79Put(s, "00-base.safetensors", a); e != nil {
		t.Fatal(e)
	}
	for k := 0; k < decoys; k++ {
		q := ma79ST([]ma79Block{ma79Decoy(t, left[0], k)})
		if e = ma79Put(s, fmt.Sprintf("0%d-decoy.safetensors", k+1), q); e != nil {
			t.Fatal(e)
		}
	}
	if e = ma79Put(s, "99-target.safetensors", b); e != nil {
		t.Fatal(e)
	}
	return s, a, b
}

func ma79Disk(path string) (logical, allocated int64) {
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		st, e := d.Info()
		if e == nil && st.Mode().IsRegular() {
			logical += st.Size()
			if x, ok := st.Sys().(*syscall.Stat_t); ok {
				allocated += x.Blocks * 512
			}
		}
		return nil
	})
	return
}
func TestMA79AppliedCompatibility(t *testing.T) {
	for _, mode := range []struct {
		name   string
		decoys int
	}{{"clean", 0}, {"shape-contaminated", 4}, {"wide-program", 0}} {
		dir := t.TempDir()
		s, base, target := ma79Fixture(t, dir, mode.name, mode.decoys)
		ma79Encodes.Store(0)
		c := AuthPolicy{MinSaving: 0.001, MaxDepth: 4, MaxBases: 3, MaxReadAmp: -1, AllowDelta: true, Apply: true, CompactNumericBases: true, Order: "oldest", Workers: 1}
		rep, e := s.AuthorityMigrate(c)
		runs := ma79Encodes.Load()
		if e != nil {
			t.Fatal(e)
		}
		plan := ma79Find(t, rep, target)
		r, e := s.authLoad(sha256.Sum256(target))
		var sha [32]byte
		var size int64
		var preferred bool
		good := sha256.Sum256(base)
		if e == nil && r != nil {
			for _, x := range r.Bases {
				if x.SHA == good {
					preferred = true
				}
			}
			if r.Form == authFormDelta && authZN7IsContainer(s.newAuthCtx(), r) {
				p := newPieceSeq(s.newAuthCtx(), r.Pieces)
				size = p.size
				h := sha256.New()
				if _, e = io.Copy(h, io.NewSectionReader(&authZN7Locked{r: p}, 0, size)); e != nil {
					t.Fatal(e)
				}
				copy(sha[:], h.Sum(nil))
			}
		}
		if mode.decoys == 0 && (plan.Reason != "zn7" || size <= 0 || !preferred) {
			t.Fatalf("fixture is not a native admitted base: %+v %d %v", plan, size, preferred)
		}
		if os.Getenv("MA79_REQUIRE_GEOMETRY") == "1" && mode.decoys > 0 && (plan.Reason != "zn7" || !preferred) {
			t.Fatalf("geometry still displaced the compatible base: %+v", plan)
		}
		s.Close()
		if _, e = gcCollect(dir, true); e != nil {
			t.Fatal(e)
		}
		if _, e = repackStore(dir, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
			t.Fatal(e)
		}
		o := defaultCompactOptions()
		o.MinBytes = 1
		if _, e = compactStore(dir, o); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		chk, e := s.Verify(true)
		if e != nil || !chk.OK() {
			t.Fatalf("store after re-open %v %v", e, chk.Issues)
		}
		ma79SignRead(t, s, "99-target.safetensors", target)
		ma79SignRead(t, s, "00-base.safetensors", base)
		fileBytes, allocated := ma79Disk(dir)
		fmt.Printf("ma79-applied mode=%s candidates=%d form=%s reason=%q targetAdded=%d nativeBytes=%d nativeSHA=%x actualBase=%v nativeEncodes=%d fileBytes=%d allocated=%d signed=8\n",
			mode.name, mode.decoys, plan.Form, plan.Reason, plan.AddedBytes, size, sha, preferred, runs, fileBytes, allocated)
		s.Close()
	}
}
