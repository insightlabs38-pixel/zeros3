package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type pqRead3641 struct {
	Off int64
	Len int
}
type pqReader3641 struct {
	b           []byte
	events      []pqRead3641
	fail, short int
}

var pqFault3641 = errors.New("controlled read failure")

func (r *pqReader3641) ReadAt(p []byte, off int64) (int, error) {
	r.events = append(r.events, pqRead3641{off, len(p)})
	if len(r.events) == r.fail {
		return 0, pqFault3641
	}
	if len(r.events) == r.short && len(p) > 0 {
		n, _ := bytes.NewReader(r.b).ReadAt(p[:len(p)-1], off)
		return n, nil
	}
	return bytes.NewReader(r.b).ReadAt(p, off)
}
func TestBacklogNativeParquetMetaReuse3641(t *testing.T) {
	for _, m := range []string{"/tmp/zs-resume/studies/3639/out/producers.json", "/tmp/zs-resume/studies/3640/out/holdouts.json", "/tmp/zs-resume/studies/3640/out/medium.json"} {
		b, e := os.ReadFile(m)
		if e != nil {
			t.Fatal(e)
		}
		var rows []struct {
			Name, Path, SHA                   string
			Physical, Footer, Rowgroups, Cols int
		}
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		for _, p := range rows {
			t.Run(p.Name, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				raw, e := os.ReadFile(p.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
					t.Fatal("actual source mismatch")
				}
				nativeLim := repStructuredParquetLimits()
				lim := nativeLim
				prior, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), lim)
				native := e == nil
				if !native {
					t.Logf("stock native metadata limit unchanged: %v; generic valid metadata comparison only", e)
					lim = repPQLimits{}
					prior, e = repPQOpen(bytes.NewReader(raw), int64(len(raw)), lim)
				}
				must(e)
				compare := func(body []byte, l repPQLimits, fail, short int, reuse bool) {
					t.Helper()
					a, b := &pqReader3641{b: body, fail: fail, short: short}, &pqReader3641{b: body, fail: fail, short: short}
					x, e := stockPQOpen3641(a, int64(len(body)), l)
					y, g := repPQOpenAfter(b, int64(len(body)), l, prior)
					if fmt.Sprint(e) != fmt.Sprint(g) || !reflect.DeepEqual(a.events, b.events) || !reflect.DeepEqual(x, y) {
						t.Fatalf("fresh read/parsed metadata mismatch: %v %v %v %v", e, g, a.events, b.events)
					}
					if (y == prior) != reuse {
						t.Fatalf("wrong parse reuse %v want %v", y == prior, reuse)
					}
				}
				compare(raw, lim, 0, 0, true)
				if !native {
					compare(raw, nativeLim, 0, 0, false)
				}
				for j := 1; j <= 3; j++ {
					compare(raw, lim, j, 0, false)
					compare(raw, lim, 0, j, false)
				}
				other := lim
				other.MaxColumns = 1
				compare(raw, other, 0, 0, false)
				changed := bytes.Clone(raw)
				at := bytes.Index(changed[prior.FooterOff:], []byte(prior.CreatedBy))
				if at >= 0 && prior.CreatedBy != "" {
					changed[int(prior.FooterOff)+at] ^= 1
					compare(changed, lim, 0, 0, false)
				} else {
					t.Fatal("actual producer created-by missing")
				}
				broken := bytes.Clone(raw)
				broken[len(broken)-1] ^= 1
				compare(broken, lim, 0, 0, false)
				truncated := raw[:len(raw)-1]
				compare(truncated, lim, 0, 0, false)
				var oldA, newA uint64
				var oldT, newT time.Duration
				for i := 0; i < 3; i++ {
					for _, reuse := range []bool{i%2 != 0, i%2 == 0} {
						r := &pqReader3641{b: raw}
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						st := time.Now()
						var f *repPQFile
						var e error
						if reuse {
							f, e = repPQOpenAfter(r, int64(len(raw)), lim, prior)
						} else {
							f, e = stockPQOpen3641(r, int64(len(raw)), lim)
						}
						elapsed := time.Since(st)
						runtime.ReadMemStats(&b)
						must(e)
						if f.Size != int64(len(raw)) || len(r.events) != 3 {
							t.Fatal("metadata read")
						}
						if reuse {
							newA += b.TotalAlloc - a.TotalAlloc
							newT += elapsed
						} else {
							oldA += b.TotalAlloc - a.TotalAlloc
							oldT += elapsed
						}
					}
				}
				t.Logf("metadata physical reads unchanged=3 bytes=%d mean wall old/new=%s/%s allocation=%d/%d", prior.FooterLen+12, oldT/3, newT/3, oldA/3, newA/3)
				if p.Cols == 3 && native {
					type occurrence struct {
						Class string
						ID    [32]byte
						Size  int
					}
					emit := func(counter *[]occurrence, fail int) repPQEmit {
						return func(class string, id [32]byte, data []byte) error {
							if sha256.Sum256(data) != id {
								t.Fatal("emitted data mismatch")
							}
							*counter = append(*counter, occurrence{class, id, len(data)})
							if len(*counter) == fail {
								return pqFault3641
							}
							return nil
						}
					}
					opt := repPQOptions{Limits: lim, Target: 4096}
					for _, fail := range []int{0, 1, 3} {
						var a, b []occurrence
						ra, rb := &pqReader3641{b: raw}, &pqReader3641{b: raw}
						x, s1, st1, e := repPQEncode(ra, int64(len(raw)), opt, emit(&a, fail))
						y, s2, st2, g := repPQEncodeAfter(rb, int64(len(raw)), opt, emit(&b, fail), prior)
						if fmt.Sprint(e) != fmt.Sprint(g) || !bytes.Equal(x, y) || !reflect.DeepEqual(s1, s2) || !reflect.DeepEqual(st1, st2) || !reflect.DeepEqual(a, b) || !reflect.DeepEqual(ra.events, rb.events) {
							t.Fatal("exact ordered emitter / late source observation changed")
						}
						if fail == 0 {
							if p.Name == "gzip.parquet" {
								if repPQCodecs(repPQCodecGzip, false) || !errors.Is(e, repPQErrUnsupported) {
									t.Fatal("exact incumbent Gzip structured refusal", e)
								}
							} else {
								must(e)
							}
							t.Logf("actual native encoded recipe bytes=%d ordered emissions=%d source reads=%d error=%v", len(x), len(a), len(ra.events), e)
						} else if !errors.Is(e, pqFault3641) {
							t.Fatal("callback failure ownership")
						}
					}
					s, e := OpenStore(t.TempDir())
					must(e)
					defer s.Close()
					builder := s.newRepBuilder(int64(len(raw)), nil, nil)
					defer builder.close()
					rep, e := builder.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
					if p.Name == "gzip.parquet" {
						if !errors.Is(e, repPQErrUnsupported) {
							t.Fatal("actual incumbent GZIP refuses structured", e)
						}
						s.setRepMode(repModePrefer)
						must(s.CreateBucket("gzip-physical"))
						func() {
							defer s.beginOp()()
							ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
							must(e)
							_, e = s.commitIngested("gzip-physical", "source.parquet", ing, "application/octet-stream", nil, putCondition{})
							must(e)
						}()
						_, sm, e := s.headServed("gzip-physical", "source.parquet")
						must(e)
						got, e := s.readServedRange(sm, 0, int64(len(raw)))
						must(e)
						if !bytes.Equal(got, raw) {
							t.Fatal("actual native GZIP fallback differs")
						}
						t.Log("GZIP actual exact read/callback failure and ordinary native fallback")
					} else {
						must(e)
						id, e := builder.finishRep(rep)
						must(e)
						must(builder.flush())
						must(builder.proof(id, int64(len(raw)), sha256.Sum256(raw)))
						call, e := builder.env.open(id)
						must(e)
						for _, off := range []int64{0, int64(len(raw) / 2), int64(len(raw) - 4096)} {
							var out bytes.Buffer
							_, e = repSCParquetRangeTo(call, &out, off, 4096)
							must(e)
							if !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
								t.Fatal("native range differs")
							}
						}
						t.Log("full native decoder proof and exact range controls passed")
					}
				}
			})
		}
	}
}

var _ io.ReaderAt = (*pqReader3641)(nil)
