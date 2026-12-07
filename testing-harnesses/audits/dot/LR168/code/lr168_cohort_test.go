package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Scope names an already-validated transport+owner+authorization view.
// Generation is a sealed registry view, not a wall-clock approximation.
type proofKey168 struct {
	scope, key string
	generation uint64
	entry      remoteRootEntry
}
type request168 struct {
	key  proofKey168
	want []remoteBundleMember
}
type receipt168 struct {
	members []remoteBundleMember
	err     error
}

func observe168(ctx context.Context, rs *remoteStore, k proofKey168) receipt168 {
	failure := func(e error) receipt168 { return receipt168{err: e} }
	var h hash.Hash
	var tail *remoteBundleTail283
	if err := rs.stream(ctx, k.key, k.entry.Size, func() io.Writer {
		h = sha256.New()
		if k.entry.Kind != 2 {
			return h
		}
		tail = &remoteBundleTail283{h: h, buf: make([]byte, int(max(0, min(k.entry.Size, 1<<20))))}
		return tail
	}); err != nil {
		return failure(fmt.Errorf("remote object %s: %w", k.key, err))
	}
	if !bytes.Equal(h.Sum(nil), k.entry.SHA256[:]) {
		return failure(fmt.Errorf("remote object %s has a different SHA-256 than its sidecars record", k.key))
	}
	if k.entry.Kind != 2 {
		return receipt168{}
	}
	if tail.filled < 16 {
		return failure(fmt.Errorf("remote bundle %s has no trailer", k.key))
	}
	footer := tail.suffix(16)
	if string(footer[8:]) != remoteBundleMagic {
		return failure(fmt.Errorf("remote bundle %s has no trailer", k.key))
	}
	n := binary.LittleEndian.Uint64(footer[:8])
	if n > uint64(tail.filled-16) {
		return failure(fmt.Errorf("remote bundle %s: trailer exceeds the bytes read", k.key))
	}
	var tr remoteBundleTrailer
	if e := json.Unmarshal(tail.suffix(16 + int(n))[:int(n)], &tr); e != nil {
		return failure(fmt.Errorf("remote bundle %s: trailer: %w", k.key, e))
	}
	return receipt168{members: tr.Members}
}

func apply168(k request168, r receipt168) error {
	if r.err != nil {
		return r.err
	}
	if k.key.entry.Kind != 2 {
		return nil
	}
	for _, m := range k.want {
		if !slices.Contains(r.members, m) {
			return fmt.Errorf("remote bundle %s does not hold pack %s at %d+%d", k.key.key, m.ID, m.Offset, m.Size)
		}
	}
	return nil
}

// Group only explicitly co-admitted consumers. All tasks have already passed
// their own local artifact and sealed registry checks. No time window or
// persistent cache is introduced, and negative transport results are not shared.
func cohort168(ctx context.Context, stores map[string]*remoteStore, requests []request168) []error {
	groups := make(map[proofKey168][]int, len(requests))
	var order []proofKey168
	for i, r := range requests {
		if _, ok := groups[r.key]; !ok {
			order = append(order, r.key)
		}
		groups[r.key] = append(groups[r.key], i)
	}
	errs := make([]error, len(requests))
	for _, k := range order {
		pos := groups[k]
		r := observe168(ctx, stores[k.scope], k)
		errs[pos[0]] = apply168(requests[pos[0]], r)
		for _, i := range pos[1:] {
			if r.err != nil {
				r = observe168(ctx, stores[k.scope], k)
			}
			errs[i] = apply168(requests[i], r)
		}
	}
	return errs
}

func TestLR168NativeCohortProof(t *testing.T) {
	type item struct {
		body    []byte
		entry   remoteRootEntry
		members []remoteBundleMember
	}
	items := map[string]item{}
	for i := 0; i < 128; i++ {
		key := fmt.Sprintf("item-%03d", i)
		n := 4096 << uint(i%6)
		b := make([]byte, n)
		for j := range b {
			b[j] = byte(i*13 + j*(i%11) + j/97)
		}
		var m []remoteBundleMember
		kind := byte(1)
		if i%3 == 0 {
			kind = 2
			m = []remoteBundleMember{{ID: "first", Offset: 0, Size: int64(n / 2)}, {ID: "second", Offset: int64(n / 2), Size: int64(n - n/2)}}
			tr, e := json.Marshal(remoteBundleTrailer{Members: m})
			if e != nil {
				t.Fatal(e)
			}
			b = append(b, tr...)
			b = binary.LittleEndian.AppendUint64(b, uint64(len(tr)))
			b = append(b, remoteBundleMagic...)
		}
		items[key] = item{b, remoteRootEntry{Kind: kind, Size: int64(len(b)), SHA256: sha256.Sum256(b)}, m}
	}
	var calls, physical atomic.Int64
	var writeFailures atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.Split(r.URL.Path, "/")
		if len(path) != 4 || r.Method != "GET" || r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		it, ok := items[path[3]]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		calls.Add(1)
		w.Header().Set("Content-Length", strconv.Itoa(len(it.body)))
		physical.Add(int64(len(it.body)))
		n, e := w.Write(it.body)
		if n != len(it.body) || e != nil {
			writeFailures.Add(1)
		}
	}))
	defer srv.Close()
	rs := map[string]*remoteStore{}
	for _, dom := range []string{"same", "other"} {
		v := newRemoteStore(remoteConfig{Endpoint: srv.URL, Bucket: "test", StoreID: dom, Region: "us-east-1"})
		v.creds = Credentials{AccessKeyID: "LR168_LOCAL_TEST", SecretAccessKey: "lr168-local-test-only"}
		defer v.close()
		rs[dom] = v
	}
	mk := func(i int, dom string, g uint64) request168 {
		key := fmt.Sprintf("item-%03d", i)
		it := items[key]
		return request168{key: proofKey168{dom, key, g, it.entry}, want: slices.Clone(it.members)}
	}
	ctx := context.Background()
	streamBytes := func() int64 { return rs["same"].stats.GetBytes.Load() + rs["other"].stats.GetBytes.Load() }
	stock := func(in []request168) []error {
		e := make([]error, len(in))
		for i, x := range in {
			e[i] = verifyRemoteObject(ctx, rs[x.key.scope], x.key.key, &imageObject{entry: x.key.entry, members: x.want})
		}
		return e
	}
	equal := func(a, b []error) {
		t.Helper()
		if len(a) != len(b) {
			t.Fatal("different len")
		}
		for i := range a {
			if fmt.Sprint(a[i]) != fmt.Sprint(b[i]) {
				t.Fatalf("%d results: %v vs %v", i, a[i], b[i])
			}
		}
	}
	// Same bytes but different scope, generation, SHA expectation and root-specific membership.
	v0, v1, v2, v3, v4 := mk(0, "same", 17), mk(0, "other", 17), mk(0, "same", 18), mk(0, "same", 17), mk(0, "same", 17)
	v3.want[0].ID = "not-a-member"
	v4.key.entry.SHA256[9] ^= 1
	z := []request168{v0, v1, v2, v3, v0, v4}
	base := stock(z)
	calls.Store(0)
	got := cohort168(ctx, rs, z)
	equal(base, got)
	if calls.Load() != 4 || got[3] == nil || got[5] == nil {
		t.Fatal("unsafe proof grouping", calls.Load(), got)
	}
	for _, roots := range []int{2, 4, 8} {
		for ratio := range 3 {
			shared := []int{0, 8, 15}[ratio]
			for shape := range 3 {
				var in []request168
				for root := 0; root < roots; root++ {
					for pos := 0; pos < 16; pos++ {
						i := pos
						if pos >= shared {
							i = shared + root*(16-shared) + pos - shared
						}
						dom, gen := "same", uint64(17)
						if shape == 1 && root%2 == 1 {
							dom = "other"
						}
						if shape == 2 {
							gen += uint64(root / 2)
						}
						v := mk(i, dom, gen)
						if len(v.want) > 0 {
							v.want = v.want[root%len(v.want) : root%len(v.want)+1]
						}
						in = append(in, v)
					}
				}
				distinct := map[proofKey168]struct{}{}
				var idealBytes int64
				for _, x := range in {
					if _, ok := distinct[x.key]; !ok {
						distinct[x.key] = struct{}{}
						idealBytes += x.key.entry.Size
					}
				}
				e := stock(in)
				for _, x := range e {
					if x != nil {
						t.Fatal(x)
					}
				}
				for round := 0; round < 3; round++ {
					for q := range 3 {
						arm := (q + round) % 3
						calls.Store(0)
						physical.Store(0)
						before := streamBytes()
						start := time.Now()
						var out []error
						if arm == 1 {
							out = cohort168(ctx, rs, in)
						} else {
							out = stock(in)
						}
						d := time.Since(start)
						equal(e, out)
						wantCalls, wantBytes := int64(len(in)), int64(0)
						for _, x := range in {
							wantBytes += x.key.entry.Size
						}
						if arm == 1 {
							wantCalls, wantBytes = int64(len(distinct)), idealBytes
						}
						if calls.Load() != wantCalls || physical.Load() != wantBytes || streamBytes()-before != wantBytes || writeFailures.Load() != 0 {
							t.Fatal(roots, ratio, shape, arm, calls.Load(), physical.Load(), wantCalls, wantBytes)
						}
						fmt.Printf("LR168 %d %d %d %d %d %d %d %d\n", roots, shared, shape, round, arm, calls.Load(), physical.Load(), d.Nanoseconds())
					}
				}
			}
		}
	}
}
