package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"slices"
	"testing"
)

type lr47Run struct{ off, n int64 }

func lr47PhysicalRuns(p lr47Dual, mode string, unit int) []lr47Run {
	if mode == "full" {
		return []lr47Run{{0, int64(len(p.r))}}
	}
	kind := "grid"
	if mode == "bands" || mode == "bands-low" {
		kind = "bands"
	}
	rng := rand.New(rand.NewSource(209411))
	rows, cols := lr47Indices(p.m, 48, kind, rng), lr47Indices(p.n, 48, kind, rng)
	w := p.d.Width()
	blocks := map[int]bool{}
	for _, r := range rows {
		for _, c := range cols {
			blocks[(r*p.n+c)*w/unit] = true
		}
	}
	if mode == "grid" || mode == "bands" {
		for j := range 512 {
			blocks[(j*(p.m*p.n-1)/511)*w/unit] = true
		}
	}
	var idx []int
	for i := range blocks {
		idx = append(idx, i)
	}
	slices.Sort(idx)
	var runs []lr47Run
	const maxMerge = 65536 // coalesce only within a bounded user request
	for _, i := range idx {
		a := int64(i * unit)
		b := min(int64(len(p.r)), a+int64(unit))
		if j := len(runs) - 1; mode != "grid-raw" && j >= 0 && runs[j].off+runs[j].n == a && b-runs[j].off <= maxMerge {
			runs[j].n = b - runs[j].off
		} else {
			runs = append(runs, lr47Run{a, b - a})
		}
	}
	return runs
}
func lr47ST(p lr47Dual, data []byte) ([]byte, int) {
	type entry struct {
		Dtype  string `json:"dtype"`
		Shape  [2]int `json:"shape"`
		Extent [2]int `json:"data_offsets"`
	}
	h, _ := json.Marshal(map[string]entry{p.name: {p.d.String(), [2]int{p.m, p.n}, [2]int{0, len(data)}}})
	for len(h)%8 != 0 {
		h = append(h, ' ')
	}
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
	out = append(out, h...)
	return append(out, data...), len(out)
}

// Exercise the exact ingest/commit path used by the serving layer.
func lr47Put(s *Store, key string, payload []byte) error {
	defer s.beginOp()()
	if err := s.HeadBucket("b"); err != nil {
		return err
	}
	ing, err := s.ingestStream(bytes.NewReader(payload), true, ingestOptions{size: int64(len(payload)), overlapFlush: true})
	if err != nil {
		return err
	}
	_, err = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	return err
}
func TestLR47PhysicalReaders(t *testing.T) {
	cfg, e := os.ReadFile(os.Getenv("LR47_CONFIG"))
	if e != nil {
		t.Fatal(e)
	}
	var x lr47Spec
	if e = json.Unmarshal(cfg, &x); e != nil {
		t.Fatal(e)
	}
	dir := os.Getenv("LR47_CORPUS")
	pairs := []struct{ a, b, cohort, role string }{
		{"oa", "ob", "pre-adjacent", "delta"},
		{"oe", "of", "mid-to-extension", "attention"},
		{"rc", "rb", "rl-adjacent-2", "attention0"},
	}
	for _, p0 := range pairs {
		var p lr47Dual
		for _, c := range lr47Read(t, dir, x, p0.a, p0.b, p0.cohort, "holdout") {
			if c.role == p0.role {
				p = c
				break
			}
		}
		if p.m == 0 {
			t.Fatal("fixture missing", p0)
		}
		ds := t.TempDir()
		a, h0 := lr47ST(p, p.l)
		b, h1 := lr47ST(p, p.r)
		s, e := OpenStore(ds)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if e = lr47Put(s, "fit/base.safetensors", a); e != nil {
			t.Fatal(e)
		}
		if e = lr47Put(s, "fit/target.safetensors", b); e != nil {
			t.Fatal(e)
		}
		s.Close()
		if _, e = repackStore(ds, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
			t.Fatal("sealing", e)
		}
		for _, phase := range []string{"packed-cdc", "after-authority"} {
			if phase == "after-authority" {
				s, e = OpenStore(ds)
				if e != nil {
					t.Fatal(e)
				}
				pol := AuthPolicy{MinSaving: 0.01, MaxDepth: 2, MaxBases: 1, MaxReadAmp: -1, AllowDelta: true, Apply: true, CompactNumericBases: true, Order: "oldest"}
				rep, e := s.AuthorityMigrate(pol)
				if e != nil {
					t.Fatal("authority policy", e)
				}
				for _, plan := range rep.Plans {
					fmt.Printf("lr47-auth-plan cohort=%s role=%s reason=%s\n", p.cohort, p.role, plan.Reason)
				}
				root, e := s.Verify(true)
				if e != nil || !root.OK() {
					t.Fatalf("store verification %v %+v", e, root)
				}
				s.Close()
				if _, e = repackStore(ds, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
					t.Fatal("authority pack", e)
				}
			}
			for _, mode := range []string{"full", "grid", "bands", "grid-low", "bands-low"} {
				s, e = OpenStore(ds)
				if e != nil {
					t.Fatal(e)
				}
				_, m0, e := s.HeadObject("b", "fit/base.safetensors")
				if e != nil {
					t.Fatal(e)
				}
				_, m1, e := s.HeadObject("b", "fit/target.safetensors")
				if e != nil {
					t.Fatal(e)
				}
				rec, e := s.authLoad(sha256.Sum256(b))
				f := "none"
				if e == nil && rec != nil {
					f = fmt.Sprint(rec.Form)
					if authZN7IsContainer(s.newAuthCtx(), rec) {
						f = "zn7"
					}
				}
				stats := &packTrace{}
				s.packTrace = stats
				type item struct {
					manifest manifestV1
					full     []byte
					data     []byte
					off      int
				}
				set := []item{{m0, a, p.l, h0}, {m1, b, p.r, h1}}
				runs := lr47PhysicalRuns(p, mode, 4096)
				var bytesReq, calls, authPieces, authBytes int64
				var usedAuth int
				for _, v := range set {
					raw := s.newAuthObjAt(v.manifest)
					var reader io.ReaderAt = raw
					var ctx *authCtx
					if phase == "after-authority" && f == "zn7" {
						id := sha256.Sum256(v.full)
						if record, _ := s.authLoad(id); record != nil {
							ctx = s.newAuthCtx()
							ctx.cc = nil // no sharing across modes or independent requests
							ctx.pieceCap = authReaderAtPieceBytes
							auth, _, err := ctx.body(id, int64(len(v.full)), 1)
							if err != nil {
								t.Fatal("native authority body", err)
							}
							reader = auth
							usedAuth++
						}
					}
					for _, r := range runs {
						dst := make([]byte, r.n)
						got, e := reader.ReadAt(dst, int64(v.off)+r.off)
						if e != nil || int64(got) != r.n || !bytes.Equal(dst, v.data[r.off:r.off+r.n]) {
							t.Fatalf("wrong physical lane: %v %d", e, got)
						}
						bytesReq += r.n
						calls++
					}
					raw.close()
					if ctx != nil {
						authPieces += ctx.st.pieceReads.Load()
						authBytes += ctx.st.pieceBytes.Load()
					}
				}
				fmt.Printf("lr47-physical cohort=%s role=%s phase=%s mode=%s authform=%s authReaders=%d calls=%d requested=%d packreads=%d chunks=%d packedBytes=%d windows=%d windowBytes=%d authPieces=%d authBytes=%d\n",
					p.cohort, p.role, phase, mode, f, usedAuth, calls, bytesReq, stats.ReadAts.Load(), stats.Chunks.Load(), stats.StoredBytes.Load(), stats.WinReads.Load(), stats.WinBytes.Load(), authPieces, authBytes)
				if stats.ReadAts.Load()+stats.WinReads.Load()+authPieces == 0 {
					t.Fatal("unmeasured path", p.cohort, phase, mode)
				}
				s.Close()
			}
		}
	}
}
