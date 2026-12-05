package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type ma78NestResolver struct {
	known map[ncNumcoreID]*ncNumcoreObject
	opens atomic.Int64
}

func (n *ma78NestResolver) Open(ctx context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	n.opens.Add(1)
	if e := ctx.Err(); e != nil {
		return ncNumcoreStored{}, e
	}
	if o := n.known[id]; o != nil {
		return ncNumcoreStored{Obj: o}, nil
	}
	return ncNumcoreStored{}, ncNumcoreErrMissing7
}
func (n *ma78NestResolver) Aux(context.Context, ncNumcoreID) ([]byte, error) {
	return nil, ncNumcoreErrMissing7
}

func ma78NewNest(t testing.TB, phase string) ([]byte, int64, string) {
	t.Helper()
	dir := os.Getenv("MA78_CORPUS")
	raw, e := os.ReadFile(filepath.Join(dir, phase+".json"))
	if e != nil {
		t.Fatal(e)
	}
	var j struct {
		Slices []struct {
			Role, Cohort, Dtype, Name, File, Sha256 string
			Rows, Cols, N                           int64
		}
	}
	if e = json.Unmarshal(raw, &j); e != nil {
		t.Fatal(e)
	}
	for _, q := range j.Slices {
		if q.Role == "attention0" && q.Cohort == "holdout" {
			p, e := os.ReadFile(filepath.Join(dir, q.File))
			h := sha256.Sum256(p)
			if e != nil || q.Dtype != "BF16" || q.Rows*q.Cols*2 != q.N || int64(len(p)) != q.N || hex.EncodeToString(h[:]) != q.Sha256 {
				t.Fatal("invalid pinned slice", q, e)
			}
			return p, q.Cols, q.Name
		}
	}
	t.Fatal("no pinned tensor", phase)
	return nil, 0, ""
}
func TestMA78NestedWorkingSets(t *testing.T) {
	ctx := context.Background()
	var full [3][]byte
	var bits [3][]byte
	var objs [3]*ncNumcoreObject
	var readers [3]*ma78Read
	res := &ma78NestResolver{known: map[ncNumcoreID]*ncNumcoreObject{}}
	for i, label := range []string{"ra", "rc", "rb"} {
		p, cols, name := ma78NewNest(t, label)
		full[i] = p
		l := &ncNumcoreLayout{Size: int64(len(p)), T: []ncNumcoreTensor{{DT: ncNumcoreDBF16, Len: int64(len(p)), Cols: cols, Name: name}}}
		var bases []ncNumcoreBaseIn
		var cands func(int) []ncNumcoreCand
		if i > 0 {
			prev := full[i-1]
			src := ncNumcoreRawSource{R: bytes.NewReader(prev), L: l}
			bases = []ncNumcoreBaseIn{{ID: ncNumcoreID(sha256.Sum256(prev)), Len: int64(len(prev)), Src: src}}
			cands = func(int) []ncNumcoreCand { return []ncNumcoreCand{{Slot: 0}} }
		}
		var record bytes.Buffer
		_, e := ncNumcoreEncode(ctx, &record, bytes.NewReader(p), l, bases, cands, nil, ncNumcoreEncOpts{Window: []int64{65536, 32768, 4096}[i], CompactBases: true, Workers: 1})
		if e != nil {
			t.Fatal(e)
		}
		bits[i] = record.Bytes()
		readers[i] = &ma78Read{p: bits[i]}
		objs[i], e = ncNumcoreOpenObject(readers[i], int64(len(bits[i])))
		if e != nil || (i > 0 && objs[i].T[0].Ref == nil) {
			t.Fatalf("test should contain native dependency %d %v", i, e)
		}
		res.known[objs[i].FileSHA] = objs[i]
	}
	for _, cache := range []int64{64 << 10, 512 << 10, 2 << 20} {
		for _, workers := range []int{1, 8} {
			for i, r := range readers {
				r.reset()
				if i < 2 {
					r.delay = 200 * time.Microsecond
				}
			}
			res.opens.Store(0)
			var out bytes.Buffer
			st, e := objs[2].DecodeTo(ctx, &out, res, ncNumcoreDecOpts{Workers: workers, CacheBytes: cache})
			if e != nil || !bytes.Equal(out.Bytes(), full[2]) {
				t.Fatal(cache, workers, e)
			}
			fmt.Printf("ma78-exact nested cache=%d workers=%d sha=%x\n", cache, workers, sha256.Sum256(out.Bytes()))
			fmt.Printf("ma78-nested cache=%d workers=%d rootReads=%d middleReads=%d rootBytes=%d middleBytes=%d opens=%d windows=%d\n",
				cache, workers, readers[0].calls.Load(), readers[1].calls.Load(), readers[0].n.Load(), readers[1].n.Load(), res.opens.Load(), st.Windows)
		}
	}
}
