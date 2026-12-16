package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type ma4284Sink struct {
	bytes.Buffer
	calls []int
	fail  error
}

func (w *ma4284Sink) Write(p []byte) (int, error) {
	w.calls = append(w.calls, len(p))
	if w.fail != nil {
		return 0, w.fail
	}
	return w.Buffer.Write(p)
}

func TestMA4284OpaqueRange(t *testing.T) {
	top := os.Getenv("ZEROS3_MA4284_ROOT")
	read := func(p string) []byte { b, e := os.ReadFile(filepath.Join(top, p)); mustOK(t, e); return b }
	type pin struct {
		File, Sha256 string
		Size         int
	}
	var old []pin
	mustOK(t, json.Unmarshal(read("ma4110/manifest.json"), &old))
	all := map[string]pin{}
	for _, p := range old {
		all[p.File] = p
	}
	var duck pin
	mustOK(t, json.Unmarshal(read("ma4270/fixture.json"), &duck))
	duck.File = "duckdb-mixed-list.parquet"
	for i, f := range []pin{all["pa_nested.parquet"], duck} {
		t.Run(f.File, func(t *testing.T) {
			src := []string{"ma4110/data", "ma4270/data"}[i]
			raw := read(filepath.Join(src, f.File))
			if len(raw) != f.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.Sha256 {
				t.Fatal("fixture proof differs", f)
			}
			lim := repStructuredParquetLimits()
			mem := map[repPQID][]byte{}
			wire, _, _, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)),
				repPQOptions{Limits: lim, Target: 64 << 10},
				func(_ string, id repPQID, p []byte) error {
					if sha256.Sum256(p) != id {
						t.Fatal("component digest")
					}
					mem[id] = bytes.Clone(p)
					return nil
				})
			mustOK(t, e)
			rec, e := repPQParseRecipe(wire, lim)
			mustOK(t, e)
			var op repPQSeg
			var opaque int
			for _, s := range rec.Segs {
				if s.Kind != repPQSegOpaque {
					continue
				}
				opaque++
				if s.Total > op.Total {
					op = s
				}
			}
			if op.Page == nil {
				t.Fatal("fixture has no opaque pages")
			}
			h, p := int64(len(op.Hdr)), int64(op.Page.Comp)
			if h < 2 || p < 8 || i == 1 && p < 128<<10 {
				t.Fatal("missing large mixed opaque geometry", opaque, h, p)
			}
			off := op.Off
			decs := []func(io.Writer, *repPQRecipe, repPQGetter, int64, int64, repPQLimits) (repPQRangeStats, error){ma4284Stock, repPQdecodeRange}
			requests := [][2]int64{{off, 1}, {off + 1, h - 1}, {off + h, 1}, {off + h + p/2, min(4096, p/2)},
				{off + h + p - 1, 1}, {off + h - 1, 2}, {off + h - 1, min(p+1, 4096)}, {off + h - 1, min(p+1, 128<<10)}, {off + h - 1, min(p+1, (256<<10)+1)}, {off, h + p}, {off + h, 0},
				{off - 1, 2}, {off + h + p - 1, 2}, {0, int64(len(raw))}}
			boom := errors.New("opaque test sentinel")
			type arm struct {
				out   string
				calls []int
				ids   []repPQID
				stats repPQRangeStats
				err   string
			}
			checks := 0
			for _, q := range requests {
				for _, mode := range []string{"normal", "getter", "short", "writer"} {
					results := [2]arm{}
					for v, dec := range decs {
						w := &ma4284Sink{}
						if mode == "writer" {
							w.fail = boom
						}
						var ids []repPQID
						get := func(id repPQID) ([]byte, error) {
							ids = append(ids, id)
							b, ok := mem[id]
							if !ok {
								return nil, boom
							}
							if id == rec.Digests[op.Member] {
								if mode == "getter" {
									return nil, boom
								}
								if mode == "short" {
									return b[:len(b)-1], nil
								}
							}
							return b, nil
						}
						st, e := dec(w, rec, get, q[0], q[1], lim)
						results[v] = arm{w.String(), w.calls, ids, st, fmt.Sprint(e)}
						if mode == "normal" && (e != nil || !bytes.Equal(w.Bytes(), raw[q[0]:q[0]+q[1]])) {
							t.Fatal(q, e)
						}
						if (mode == "getter" || mode == "short") && q[0] == off && q[1] == 1 && (e == nil || w.Len() != 0 || len(w.calls) != 0) {
							t.Fatal("header was written before component verification")
						}
					}
					if !reflect.DeepEqual(results[0], results[1]) {
						t.Fatal("stock shape, bytes, source or error drift", q, mode)
					}
					checks++
				}
			}
			l := &repLab{t: t, dir: t.TempDir(), mode: repModePrefer, want: map[string][]byte{}}
			l.open()
			t.Cleanup(l.close)
			mustOK(t, l.s.CreateBucket("b"))
			l.put(f.File, raw)
			l.offline(func() {})
			m, _ := l.manifest(f.File)
			typed := false
			if repHasRoot(l.s, m.manifestUUID) {
				root := repMustRoot(t, l.s, m.manifestUUID)
				source := l.s.newRepSource(root.Descs, nil)
				c, e := (&repEnv{Src: source, Limits: repProdLimits}).open(root.Rep)
				mustOK(t, e)
				typed = c.Rep.Kind == repKindParquet
				if typed {
					onWire, e := repSCparquetRecipe(c)
					mustOK(t, e)
					onDisk, e := repPQParseRecipe(onWire, lim)
					mustOK(t, e)
					if len(onDisk.Segs) != len(rec.Segs) {
						t.Fatal("staged shape differs")
					}
				}
				source.close()
			}
			if i == 1 && !typed {
				t.Fatal("missing actual large opaque Parquet root")
			}
			signed := gf2SignedReader(t, &authLab{t: t, dir: l.dir, s: l.s})
			prior := l.s.rep.rangeReads.Load()
			var signedN int64
			for _, q := range requests {
				if q[1] == 0 || q[1] == int64(len(raw)) {
					continue
				}
				if got := signed(f.File, int(q[0]), int(q[1])); !bytes.Equal(got, raw[q[0]:q[0]+q[1]]) {
					t.Fatal("signed range differs", q)
				}
				signedN++
			}
			if typed && l.s.rep.rangeReads.Load()-prior != signedN {
				t.Fatal("signed typed path not exercised")
			}
			get := func(id repPQID) ([]byte, error) {
				p, ok := mem[id]
				if !ok {
					return nil, boom
				}
				return p, nil
			}
			trials, repeats := 6, 48
			if testRace {
				trials, repeats = 1, 4
			}
			for _, q := range []struct {
				name   string
				off, n int64
			}{{"header", off + 1, h - 1}, {"payload", off + h + p/2, min(4096, p/2)}, {"cross", off + h - 1, 2}, {"cross4k", off + h - 1, min(p+1, 4096)}, {"cross128k", off + h - 1, min(p+1, 128<<10)}, {"above", off + h - 1, min(p+1, (256<<10)+1)}} {
				for r := range trials {
					for j := range 2 {
						v := (j + r) & 1
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						for range repeats {
							_, e := decs[v](io.Discard, rec, get, q.off, q.n, lim)
							mustOK(t, e)
						}
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&after)
						t.Logf("MA4284 trial fixture=%s class=%s round=%d arm=%d loops=%d alloc=%d ns=%d", f.File, q.name, r, v, repeats, after.TotalAlloc-before.TotalAlloc, ns)
					}
				}
			}
			t.Logf("MA4284 exact fixture=%s checks=%d signed=%d typed=%t opaque=%d largest=%d", f.File, checks, signedN, typed, opaque, p)
		})
	}
}
