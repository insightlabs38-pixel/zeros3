package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma1033Data(t testing.TB, f string) []byte {
	t.Helper()
	fd, e := os.Open("../../ma849/archives/" + f)
	if e != nil {
		t.Fatal(e)
	}
	g, e := gzip.NewReader(fd)
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(io.LimitReader(g, 224<<10))
	g.Close()
	fd.Close()
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma1033Fixtures(t testing.TB, f string) (objs [][]byte) {
	a := ma1033Data(t, f)
	for i := range 4 {
		b := slices.Clone(a)
		for j := i * (20 << 10); j < len(b); j += 73 << 10 {
			n := min(len(b)-j, 8192)
			copy(b[j:], genRandomBytes(int64(93+i+j), n))
		}
		objs = append(objs, b)
	}
	b := slices.Clone(a)
	for i := range 112 {
		b[700+i*1703] ^= byte(i + 7)
	}
	return append(objs, b)
}
func ma1033Direct(t testing.TB, kind int) ([]dwDcoreOp, *dwDcoreIndex) {
	src := genRandomBytes(44881, 64<<10)
	x, e := dwDcoreBuildIndex([][]byte{src}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	other := genRandomBytes(114797, 80<<10)
	var ops []dwDcoreOp
	for i := range 1024 {
		var v dwDcoreOp
		at := int64(i * 80)
		switch {
		case kind == 0 || (kind == 1 && i%12 != 0):
			v = dwDcoreOp{TPos: at, Base: 0, N: 80, Off: int64(i)}
		case kind == 2 && i%3 == 0:
			v = dwDcoreOp{TPos: at, Base: -1, N: 80, Lit: src[i*7 : i*7+80]}
		default:
			v = dwDcoreOp{TPos: at, Base: -1, N: 80, Lit: other[i*79 : i*79+80]}
		}
		ops = append(ops, v)
	}
	return ops, x
}
func TestMA1035RefineExact(t *testing.T) {
	for i := range 5 {
		ops, x := ma1033Direct(t, i)
		if i == 4 {
			ops[0].Base = -4
			ops[0].Off = 6
		}
		orig, s := ma1033OldRefine(ops, x, 1)
		for _, mode := range []int64{7} {
			_ = mode
			got, g := authRefine(ops, x, 1)
			if s != g || !reflect.DeepEqual(orig, got) {
				t.Fatalf("refine kind=%d mode=%d saved=%d/%d", i, mode, s, g)
			}
		}
	}
}
func TestMA1035GraphExact(t *testing.T) {
	receipts := map[string][2]string{
		"jq-1.8.1.tar.gz":       {"ffbd204ccc190b0c803b4d480b6a92a51fd18c9b598ff3600bb00bc8e883e190", "7bf8d824d1cef8637216cb1060739848052e51d02d1e409f2fc7209ab0fd323f"},
		"release-1.29.4.tar.gz": {"c3ddc62e925d0ddc9ce10c6fbfcc705f529e3de1b4b68666c3417065c23e7220", "9f29a48d4e06123d7ecca8ca2a0e0320d80810fdfb0cf9f288f13f56bd8094da"},
		"curl-8_17_0.tar.gz":    {"c9bf136acc5006ce7a88ab9e578bcc4d4af8b2467283b64362c142fe50fa2c88", "efe995e87df95e47d3082b02d13f1cd0650e016534e3f93d45751535fbc8a98e"},
	}
	for _, f := range []string{"jq-1.8.1.tar.gz", "release-1.29.4.tar.gz", "curl-8_17_0.tar.gz"} {
		obj := ma1033Fixtures(t, f)
		l := newAuthLab(t)
		for i, b := range obj {
			l.put(fmt.Sprintf("cohort-%02d", i), b)
		}
		p := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", MaxDepth: 2, MaxBases: 3, AllowDelta: true}, Profile: "archive", Discovery: "sketch", Locality: []int{0}}
		p.Bucket = "b"
		for i := range 2 {
			p.Apply = i == 1
			var m, n runtime.MemStats
			runtime.ReadMemStats(&m)
			start := time.Now()
			v, e := l.s.AuthorityOptimize(context.Background(), p)
			wall := time.Since(start)
			runtime.ReadMemStats(&n)
			if e != nil {
				t.Fatal(e)
			}
			if p.Apply && (v.Applied < 1 || v.Failed != 0) {
				t.Fatalf("expected materialized delta: %+v", v)
			}
			rec := struct {
				Options, Encodes, Applied int
				Planned, Local            OptimizeState
				Changes                   []OptimizeChange
			}{v.Options, v.Encodes, v.Applied, v.Planned, v.Local, v.Changes}
			b, e := json.Marshal(rec)
			if e != nil {
				t.Fatal(e)
			}
			d := fmt.Sprintf("%x", sha256.Sum256(b))
			if d != receipts[f][i] {
				t.Fatalf("%s apply=%v got %s want %s", f, p.Apply, d, receipts[f][i])
			}
			t.Logf("MA1035 f=%s apply=%v bytes=%d allocs=%d ns=%d hash=%s", f, p.Apply, n.TotalAlloc-m.TotalAlloc, n.Mallocs-m.Mallocs, wall.Nanoseconds(), d)
		}
		l.close()
		l.open()
		l.exact("reopened clean exact refinement")
		l.verifyOK("reopened clean exact refinement")
		read := gf2SignedReader(t, l)
		for i, b := range obj {
			got := read(fmt.Sprintf("cohort-%02d", i), 333, 4096)
			if !bytes.Equal(got, b[333:333+4096]) {
				t.Fatal("signed range differs")
			}
		}
		l.close()
	}
}
