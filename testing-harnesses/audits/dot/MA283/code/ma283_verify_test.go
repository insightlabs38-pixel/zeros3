package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type object283 struct {
	body  []byte
	info  imageObject
	want  string
	split bool
}

func bundle283(t *testing.T, raw []byte, members []remoteBundleMember, pad int) []byte {
	t.Helper()
	tr, e := json.Marshal(remoteBundleTrailer{Members: members})
	if e != nil {
		t.Fatal(e)
	}
	tr = append(tr, bytes.Repeat([]byte{' '}, pad)...)
	out := append(append([]byte(nil), raw...), tr...)
	out = binary.LittleEndian.AppendUint64(out, uint64(len(tr)))
	return append(out, remoteBundleMagic...)
}
func remote283(body []byte, kind byte, members []remoteBundleMember, want string, retry bool) object283 {
	return object283{body: body, info: imageObject{entry: remoteRootEntry{Kind: kind, Size: int64(len(body)), SHA256: sha256.Sum256(body)}, members: members}, want: want, split: retry}
}
func TestMA283NativeVerifierDifferential(t *testing.T) {
	raw := make([]byte, 4<<20)
	for i := range raw {
		raw[i] = byte(i*45 + i/789)
	}
	parts := []remoteBundleMember{{ID: "sample", Offset: 0, Size: 65536}, {ID: "next", Offset: 65536, Size: 65536}}
	cases := map[string]object283{}
	for _, n := range []int{0, 1, 17, 48 << 10, 1 << 20, (1 << 20) + 1, 4 << 20} {
		size := strconv.Itoa(n)
		cases["raw-"+size] = remote283(raw[:n], 1, nil, "", false)
		cases["bundle-"+size] = remote283(bundle283(t, raw[:n], parts, 0), 2, parts, "", false)
	}
	under := bundle283(t, raw[:1<<20], parts, 0)
	maxPad := (1 << 20) - (len(under) - (1 << 20))
	maxBody := bundle283(t, raw[:163], parts, maxPad)
	cases["largest-tail"] = remote283(maxBody, 2, parts, "", false)
	cases["over-tail"] = remote283(bundle283(t, raw[:163], parts, maxPad+1), 2, parts, "trailer exceeds", false)
	cases["short-tail"] = remote283(raw[:15], 2, parts, "no trailer", false)
	cases["different-member"] = remote283(under, 2, []remoteBundleMember{{ID: "other", Offset: 0, Size: 1}}, "does not hold pack", false)
	cases["retry-raw"] = remote283(raw[:48<<10], 1, nil, "", true)
	cases["retry-bundle"] = remote283(under, 2, parts, "", true)
	wrong := remote283(raw[:48<<10], 1, nil, "different SHA-256", false)
	wrong.info.entry.SHA256[0] ^= 1
	cases["digest"] = wrong
	var attempts atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := strings.TrimPrefix(r.URL.Path, "/test/test/")
		spec, ok := cases[k]
		if !ok || r.Method != "GET" || r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(spec.body)))
		if spec.split && attempts.Add(1)%2 == 1 {
			w.Write(spec.body[:len(spec.body)/2])
			return
		}
		w.Write(spec.body)
	}))
	defer srv.Close()
	rs := newRemoteStore(remoteConfig{Endpoint: srv.URL, Bucket: "test", StoreID: "test", Region: "us-east-1"})
	defer rs.close()
	rs.creds = Credentials{AccessKeyID: "MA283_LOCAL_TEST", SecretAccessKey: "ma283-local-test-only"}
	ctx := context.Background()
	for key, v := range cases {
		before := rs.stats.Retries.Load()
		a, b := ma283StockVerifyRemoteObject(ctx, rs, key, &v.info), verifyRemoteObject(ctx, rs, key, &v.info)
		if fmt.Sprint(a) != fmt.Sprint(b) || ((a == nil) != (v.want == "")) || (a != nil && !strings.Contains(a.Error(), v.want)) {
			t.Fatalf("%s: stock=%v new=%v wanted=%q", key, a, b, v.want)
		}
		if v.split && rs.stats.Retries.Load()-before != 2 {
			t.Fatal("retry reset", key, rs.stats.Retries.Load()-before)
		}
	}
	if testing.Short() {
		return
	}
	for _, key := range []string{"raw-49152", "raw-1048576", "raw-4194304", "bundle-49152", "bundle-1048576", "bundle-4194304", "largest-tail"} {
		v := cases[key]
		for round := 0; round < 7; round++ {
			for at := 0; at < 3; at++ {
				arm := (round + at) % 3
				fn := ma283StockVerifyRemoteObject
				if arm == 1 {
					fn = verifyRemoteObject
				}
				runtime.GC()
				var m, n runtime.MemStats
				runtime.ReadMemStats(&m)
				start := time.Now()
				for range 20 {
					if err := fn(ctx, rs, key, &v.info); err != nil {
						t.Fatal(err)
					}
				}
				wall := time.Since(start)
				runtime.ReadMemStats(&n)
				fmt.Printf("MA283 %s %d %d %d %d %d\n", key, round, arm, len(v.body), n.TotalAlloc-m.TotalAlloc, wall.Nanoseconds())
			}
		}
	}
}

func TestMA283TailSuffixGeometry(t *testing.T) {
	var all []byte
	for _, limit := range []int{1, 2, 3, 7, 16, 97, 1024} {
		for _, step := range []int{1, 2, 3, 7, 16, 31, 97, 2049} {
			w := &remoteBundleTail283{h: sha256.New(), buf: make([]byte, limit)}
			all = all[:0]
			for i := range 31 {
				p := make([]byte, (i*step+2)%(step+1))
				for j := range p {
					p[j] = byte(i*63 + j*19)
				}
				n, err := w.Write(p)
				if n != len(p) || err != nil {
					t.Fatal(n, err)
				}
				all = append(all, p...)
				if w.filled != min(limit, len(all)) {
					t.Fatal("filled", limit, step, i, w.filled)
				}
				for _, n := range []int{0, min(16, w.filled), w.filled / 2, w.filled} {
					want := all[len(all)-n:]
					if !bytes.Equal(w.suffix(n), want) {
						t.Fatal("suffix", limit, step, i, n)
					}
				}
			}
			sum := sha256.Sum256(all)
			if !bytes.Equal(sum[:], w.h.Sum(nil)) {
				t.Fatal("hash", limit, step)
			}
		}
	}
}
