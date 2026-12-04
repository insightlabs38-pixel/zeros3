package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
)

type lr14GzipState struct {
	sink bytes.Buffer
	w    *gzip.Writer
	r    *gzip.Reader
}

func (z *lr14GzipState) measure(src []byte) int {
	if len(src) < 128 {
		return len(src)
	}
	z.sink.Reset()
	if z.w == nil {
		z.w, _ = gzip.NewWriterLevel(&z.sink, gzip.BestSpeed)
	} else {
		z.w.Reset(&z.sink)
	}
	z.w.Write(src)
	z.w.Close()
	n := z.sink.Len() + 1
	if z.r == nil {
		var e error
		z.r, e = gzip.NewReader(bytes.NewReader(z.sink.Bytes()))
		if e != nil {
			panic(e)
		}
	} else if e := z.r.Reset(bytes.NewReader(z.sink.Bytes())); e != nil {
		panic(e)
	}
	got, e := io.ReadAll(z.r)
	z.r.Close()
	if e != nil || !bytes.Equal(src, got) {
		panic("warm gzip did not reproduce body")
	}
	return min(len(src), n)
}
func BenchmarkLR14WarmGzip(b *testing.B) {
	for _, n := range []int{1, 128, 2048} {
		msgs := lr14CostTranscript(b, n)
		want := 0
		for _, m := range msgs {
			want += lr14Gzip(m.req) + lr14Gzip(m.res)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var z lr14GzipState
			sum := 0
			for _, m := range msgs {
				sum += z.measure(m.req) + z.measure(m.res)
			}
			if sum != want {
				b.Fatal("reset changed gzip size")
			}
			b.ReportAllocs()
			for b.Loop() {
				total := 0
				for _, m := range msgs {
					total += z.measure(m.req) + z.measure(m.res)
				}
				lr14Sink = total
			}
		})
	}
}

func TestLR14HealthyTurnover(t *testing.T) {
	for _, fast := range []bool{false, true} {
		t.Run(fmt.Sprint(fast), func(t *testing.T) {
			d, s := lr14OpenStore(t), lr14OpenStore(t)
			if _, e := lr14Put(d, "namespace", "replica/key.txt", []byte("previous revision")); e != nil {
				t.Fatal(e)
			}
			if _, e := lr14Put(s, "namespace", "source/key.txt", []byte("next revision")); e != nil {
				t.Fatal(e)
			}
			scopeD := projectionScope{bucket: "namespace", prefix: "replica", boundary: lr14Boundary}
			scopeS := projectionScope{bucket: "namespace", prefix: "source", boundary: lr14Boundary}
			creds := Credentials{AccessKeyID: "lr14-turnover", SecretAccessKey: "lr14-fixture-only"}
			a, b := NewServer(d, creds, defaultRegion), NewServer(s, creds, defaultRegion)
			a.projections, b.projections = &projectionCache{}, &projectionCache{}
			a.projectionMirror, b.projectionMirror = true, true
			da, sb := httptest.NewServer(a), httptest.NewServer(b)
			defer da.Close()
			defer sb.Close()
			cfgD := syncClientConfig{Endpoint: da.URL, Bucket: scopeD.bucket, Creds: creds, Region: defaultRegion, HTTPClient: da.Client()}
			cfgS := syncClientConfig{Endpoint: sb.URL, Bucket: scopeS.bucket, Creds: creds, Region: defaultRegion, HTTPClient: sb.Client()}
			var traffic lr14Meter
			ctx := context.Background()
			left, right := lr14SignedTransport(ctx, cfgD, scopeD, &traffic), lr14SignedTransport(ctx, cfgS, scopeS, &traffic)
			prior := left.exchange
			var once sync.Once
			var editErr error
			left.exchange = func(op byte, tok [16]byte, data []byte) ([]byte, error) {
				if op == projectionBranchesRequest {
					once.Do(func() {
						_, editErr = lr14Put(d, "namespace", "replica/local.txt", []byte("legitimate new local object"))
					})
					if editErr != nil {
						return nil, editErr
					}
				}
				return prior(op, tok, data)
			}
			st := &lr14Waves{limit: 4600, perWave: 2300, fixed: 128}
			var err error
			if fast {
				_, err = lr14CompareOverlap(left, right, true, st)
			} else {
				_, err = projectionCompare(left, right, true)
			}
			if !errors.Is(err, errProjectionStale) || editErr != nil {
				t.Fatalf("healthy changed generation: %v (%v)", err, editErr)
			}
			left.exchange = prior // recover from the ordinary generation change.
			expected, err := projectionCompare(left, right, true)
			if err != nil || len(expected.edits) != 2 {
				t.Fatalf("fresh stock compare: %+v %v", expected, err)
			}
			got, err := lr14CompareOverlap(left, right, true, &lr14Waves{limit: 4600, perWave: 2300, fixed: 128})
			if err != nil || !reflect.DeepEqual(got, expected) {
				t.Fatalf("fresh overlapped compare: %v", err)
			}
			t.Logf("TURNOVER,fast=%t,stale_refused=true,fresh_changes=%d", fast, len(got.edits))
		})
	}
}

func TestLR14Intermediate(t *testing.T) {
	for _, fam := range []string{"go", "kube", "python", "development"} {
		k := lr14KeysFor(t, fam)[:4096]
		for _, changes := range []int{8, 16} {
			t.Run(fmt.Sprintf("%s/%d", fam, changes), func(t *testing.T) {
				l, r := lr14MakeTarget(k, changes, false)
				ld, rs := lr14TreeFor(t, l), lr14TreeFor(t, r)
				ds := projectionScope{bucket: "to", prefix: "replica", boundary: lr14Boundary}
				ss := projectionScope{bucket: "from", prefix: "source", boundary: lr14Boundary}
				var m lr14Meter
				expected, e := projectionCompare(lr14Local(ld.tree, ds, &m, false), lr14Local(rs.tree, ss, &m, false), true)
				if e != nil {
					t.Fatal(e)
				}
				lr14Oracle(t, expected, l, r, true)
				fixed := len(projectionRequestBody(ds, projectionBranchesRequest, [16]byte{}, nil)) + len(projectionRequestBody(ss, projectionBranchesRequest, [16]byte{}, nil)) + 64
				for _, v := range []struct {
					n         string
					max, wave int
				}{{"bounded", 4600, 2300}, {"wide", 70000, 35000}} {
					var p lr14Meter
					st := &lr14Waves{limit: v.max, perWave: v.wave, fixed: fixed}
					got, e := lr14CompareOverlap(lr14Local(ld.tree, ds, &p, false), lr14Local(rs.tree, ss, &p, false), true, st)
					if e != nil || !reflect.DeepEqual(got, expected) || p.c.plain-m.c.plain > st.spent {
						t.Fatalf("shape compare %v", e)
					}
					t.Logf("MID,%s,%d,%s,%d,%d,%d,%d,%d", fam, changes, v.n, expected.rounds, st.steps, m.c.plain, p.c.plain, st.spent)
				}
			})
		}
	}
}
