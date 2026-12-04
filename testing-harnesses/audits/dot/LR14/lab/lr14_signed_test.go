package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"
)

type lr14Delay struct {
	under http.RoundTripper
	delay time.Duration
}

func (d lr14Delay) RoundTrip(r *http.Request) (*http.Response, error) {
	if d.delay > 0 {
		timer := time.NewTimer(d.delay)
		defer timer.Stop()
		select {
		case <-r.Context().Done():
			return nil, r.Context().Err()
		case <-timer.C:
		}
	}
	return d.under.RoundTrip(r)
}

func lr14OpenStore(t *testing.T) *Store {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e := s.CreateBucket("namespace"); e != nil {
		t.Fatal(e)
	}
	return s
}
func lr14SignedTransport(ctx context.Context, config syncClientConfig, scope projectionScope, m *lr14Meter) *projectionPeer {
	before := projectionHTTP(ctx, config, scope)
	return &projectionPeer{boundary: scope.boundary, exchange: func(op byte, token [16]byte, d []byte) ([]byte, error) {
		raw, e := before(op, token, d)
		if e == nil {
			m.add(op, lr14Charge{plain: len(projectionRequestBody(scope, op, token, d)) + len(raw) + 32})
		}
		return raw, e
	}}
}
func TestLR14Signed(t *testing.T) {
	sizes := []int{64}
	reps := 1
	shifts := []int{0, 1, 8, 32}
	delays := []int{0}
	if os.Getenv("LR14_PHASE") == "holdout" {
		sizes = []int{64, 256}
		reps = 5
		shifts = []int{0, 1, 8, -1}
		delays = []int{0, 25, 75}
	}
	creds := Credentials{AccessKeyID: "lr14-user", SecretAccessKey: "lr14-local-fixture-only"}
	for _, n := range sizes {
		for _, requested := range shifts {
			shift := requested
			if shift < 0 {
				shift = n / 2
			}
			t.Run(fmt.Sprintf("%d/%d", n, shift), func(t *testing.T) {
				d, s := lr14OpenStore(t), lr14OpenStore(t)
				ds := projectionScope{bucket: "namespace", prefix: "replica", boundary: lr14Boundary}
				ss := projectionScope{bucket: "namespace", prefix: "source", boundary: lr14Boundary}
				for i := 0; i < n; i++ {
					name := fmt.Sprintf("folder-%02d/file-%04d.dat", i%8, i)
					data := []byte(fmt.Sprintf("healthy exact fixture document %d", i))
					if _, e := lr14Put(d, "namespace", "replica/"+name, data); e != nil {
						t.Fatal(e)
					}
					if i < shift {
						if i%3 == 1 {
							continue
						}
						if i%3 == 2 {
							name = "new/" + name
						}
						data = append(data, byte('x'))
					}
					if _, e := lr14Put(s, "namespace", "source/"+name, data); e != nil {
						t.Fatal(e)
					}
				}
				a, b := NewServer(d, creds, defaultRegion), NewServer(s, creds, defaultRegion)
				a.projections, b.projections = &projectionCache{}, &projectionCache{}
				a.projectionMirror, b.projectionMirror = true, true
				da, sb := httptest.NewServer(a), httptest.NewServer(b)
				defer da.Close()
				defer sb.Close()
				fixed := len(projectionRequestBody(ds, projectionBranchesRequest, [16]byte{}, nil)) + len(projectionRequestBody(ss, projectionBranchesRequest, [16]byte{}, nil)) + 64
				for _, delay := range delays {
					// Use warm entry and ordinary keepalive with no connection cap changes.
					dh, sh := da.Client(), sb.Client()
					baseD, baseS := dh.Transport, sh.Transport
					dh.Transport = lr14Delay{baseD, time.Millisecond * time.Duration(delay)}
					sh.Transport = lr14Delay{baseS, time.Millisecond * time.Duration(delay)}
					cfgD := syncClientConfig{Endpoint: da.URL, Bucket: ds.bucket, Creds: creds, Region: defaultRegion, HTTPClient: dh}
					cfgS := syncClientConfig{Endpoint: sb.URL, Bucket: ss.bucket, Creds: creds, Region: defaultRegion, HTTPClient: sh}
					ctx := context.Background()
					var warm lr14Meter
					expected, e := projectionCompare(lr14SignedTransport(ctx, cfgD, ds, &warm), lr14SignedTransport(ctx, cfgS, ss, &warm), true)
					if e != nil || len(expected.edits) != shift+shift/3 {
						t.Fatalf("unexpected native setup: %v got %d", e, len(expected.edits))
					}
					for r := 0; r < reps; r++ {
						order := [2]bool{false, true}
						if r%2 != 0 {
							order = [2]bool{true, false}
						}
						var before, after lr14Meter
						for _, fast := range order {
							m := &before
							if fast {
								m = &after
							}
							x, y := lr14SignedTransport(ctx, cfgD, ds, m), lr14SignedTransport(ctx, cfgS, ss, m)
							at := time.Now()
							st := &lr14Waves{limit: 4600, perWave: 2300, fixed: fixed}
							var got projectionPlan
							if fast {
								got, e = lr14CompareOverlap(x, y, true, st)
							} else {
								got, e = projectionCompare(x, y, true)
								st.steps = got.rounds
							}
							ns := time.Since(at).Nanoseconds()
							if e != nil || !reflect.DeepEqual(got, expected) {
								t.Fatalf("signed native plan differs: %v", e)
							}
							t.Logf("SIGNED,%d,%d,%d,%d,%t,%d,%d,%d,%d,%d", n, shift, delay, r, fast, m.req, m.c.plain, st.steps, st.spent, ns)
						}
						if after.c.plain-before.c.plain > 4600 || shift == 0 && (after.c.plain != before.c.plain || after.req != before.req) {
							t.Fatal("signed budget mismatch")
						}
					}
					dh.Transport, sh.Transport = baseD, baseS
				}
			})
		}
	}
}

func lr14Put(s *Store, bucket, key string, data []byte) (*objectEntry, error) {
	defer s.beginOp()()
	ing, err := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
	if err != nil {
		return nil, err
	}
	return s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
}
