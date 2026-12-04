package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func ma19Sum(i int) [32]byte {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(i))
	return sha256.Sum256(b[:])
}
func ma19Policy(n int) tierPolicy {
	var p tierPolicy
	for sc := range numScopes {
		p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Tier: tier(int(sc) % int(numTiers)).String()})
		for i := range n {
			b := fmt.Sprintf("b%04d", i%53)
			x := fmt.Sprintf("unit/%04d/sub/", i)
			p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Tier: tier(i % int(numTiers)).String(), Bucket: b, Prefix: x})
		}
		if n > 2 {
			p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Tier: tierWarm.String(), Bucket: "b0000"})
			p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Tier: tierHot.String(), Bucket: "b0000", Prefix: "unit/"})
			p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Tier: tierCold.String(), Bucket: "b0000", Prefix: "資料/"})
		}
	}
	p.canonicalize()
	return p
}
func ma19Targets(n int) (*tierTargets, reachabilityResult) {
	tg := &tierTargets{want: make(map[string]chunkWant, n)}
	rr := reachabilityResult{ChunkLength: make(map[string]int64, n)}
	for i := range n {
		id := ma19Sum(i)
		name := hex.EncodeToString(id[:])
		tt := tier(i % int(numTiers))
		mask := uint8(1 << tt)
		if i%5 == 0 {
			mask |= 1 << tierCold
		}
		tg.want[name] = chunkWant{t: tt, mask: mask}
		rr.ChunkLength[name] = int64(1024 + i*19)
	}
	return tg, rr
}
func ma19Pack(t testing.TB, n int) (*Store, *packState, *tierTargets, map[[32]byte]int64) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	ds := map[[32]byte][]byte{}
	var batch []compactCandidate
	tg := &tierTargets{want: map[string]chunkWant{}}
	loose := map[[32]byte]int64{}
	for i := range n {
		p := ma19Sum(i)
		raw := bytes.Repeat(p[:], 12+i%93)
		sum := sha256.Sum256(raw)
		ds[sum] = raw
		batch = append(batch, compactCandidate{sum: sum, size: int64(len(raw))})
		if i%7 != 0 {
			kind := tier((i / 5) % int(numTiers))
			tg.want[hex.EncodeToString(sum[:])] = chunkWant{t: kind, mask: 1 << kind}
		}
		if i%11 == 0 {
			loose[sum] = int64(len(raw))
		}
	}
	path, entries, e := s.stagePack(tierHot, batch, func(sum [32]byte) ([]byte, error) { return ds[sum], nil }, func(_ compactCandidate, e error) error { return e }, nil)
	if e != nil {
		t.Fatal(e)
	}
	info, _, e := statPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	published := filepath.Join(filepath.Dir(path), info.id+packFileSuffix)
	if e := os.Rename(path, published); e != nil {
		t.Fatal(e)
	}
	info, _, e = loadPackFile(published)
	if e != nil {
		t.Fatal(e)
	}
	st := &packState{}
	for _, v := range []tier{tierHot, tierWarm, tierCold, tierWarm, tierHot} {
		info.tier = v
		next, e := st.withPack(info, entries)
		if e != nil {
			t.Fatal(e)
		}
		st = next
	}
	return s, st, tg, loose
}

type ma19Transport func(*http.Request) (*http.Response, error)

func (f ma19Transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func ma19Remote(data []byte, truncate int) (*remoteStore, *atomic.Int64) {
	n := new(atomic.Int64)
	r := newRemoteStore(remoteConfig{Endpoint: "http://127.0.0.1", Bucket: "cold-bucket", Prefix: "test/", StoreID: "fixture", Region: "local"})
	r.creds = Credentials{AccessKeyID: "MA19LOCALKEY", SecretAccessKey: "fixture-only-secret"}
	r.http = &http.Client{Transport: ma19Transport(func(req *http.Request) (*http.Response, error) {
		i := n.Add(1)
		v := strings.TrimPrefix(req.Header.Get("Range"), "bytes=")
		a, b, ok := strings.Cut(v, "-")
		x, e := strconv.Atoi(a)
		y, z := strconv.Atoi(b)
		if !ok || e != nil || z != nil || x < 0 || y >= len(data) || x > y {
			return nil, fmt.Errorf("bad local measurement range: %q", v)
		}
		h := make(http.Header)
		h["Content-Range"] = []string{"bytes " + v + "/" + strconv.Itoa(len(data))}
		src := data[x : y+1]
		if i == 1 && truncate > 0 && truncate < len(src) {
			src = src[:truncate]
		}
		return &http.Response{StatusCode: http.StatusPartialContent, Header: h, ContentLength: int64(y - x + 1), Body: io.NopCloser(bytes.NewReader(src)), Request: req}, nil
	})}
	return r, n
}
func ma19Bytes(n int) []byte {
	x := make([]byte, n)
	for i := range x {
		x[i] = byte(i*491/37 + i/113)
	}
	return x
}
func ma19VerifyFill(t testing.TB, pages []*remotePage, data []byte, first int64) {
	t.Helper()
	for i, p := range pages {
		<-p.ready
		start := (first + int64(i)) * remotePageBytes
		if p.err != nil || int64(len(p.data)) != min(remotePageBytes, int64(len(data))-start) || !bytes.Equal(p.data, data[start:start+int64(len(p.data))]) {
			t.Fatal("fill bytes", i, p.err)
		}
	}
}
func TestMA19Equality(t *testing.T) {
	for _, n := range []int{0, 8, 4096} {
		p := ma19Policy(n)
		a, b := p.resolver(), p.resolverMA19()
		for i := 0; i < max(20, n); i++ {
			bucket := fmt.Sprintf("b%04d", i%53)
			key := fmt.Sprintf("unit/%04d/sub/object", i)
			for _, v := range []string{key, "unit/other", "資料/東京", "different"} {
				for sc := range numScopes {
					if a.resolve(sc, bucket, v) != b.resolve(sc, bucket, v) {
						t.Fatal("tier rank", sc, bucket, v, n)
					}
				}
			}
			if a.resolve(scopeHistory, "outside", key) != b.resolve(scopeHistory, "outside", key) {
				t.Fatal("scope default")
			}
		}
	}
	s, st, tg, loose := ma19Pack(t, 256)
	for idx := range st.packs {
		a, e := s.classifyPack(st, int32(idx), tg, loose)
		b, ee := s.classifyPackMA19(st, int32(idx), tg, loose)
		if a != b || e != nil || ee != nil {
			t.Fatal("classification", idx, e, ee, a, b)
		}
	}
	ds, rr := ma19Targets(49153)
	var a, b RebalanceResult
	s.summarizeTargets(rr, ds, &a)
	s.summarizeTargetsMA19(rr, ds, &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("placement summary")
	}
	for _, n := range []int64{1, 16 << 10, 3 << 20, 1 << 32} {
		off, size := int64(87), n+999
		good := fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, size)
		if checkContentRange(good, off, n, size) != nil || checkContentRangeMA19(good, off, n, size) != nil {
			t.Fatal("canonical receipt", n)
		}
	}
	data := ma19Bytes(int(31*remotePageBytes + 119))
	for _, use := range []bool{false, true} {
		r, n := ma19Remote(data, 0)
		// Fill read runs with ready holes and a final partial page.
		for _, k := range []int64{3, 7, 15} {
			p, _ := r.acquire("immutable", k, k)
			p[0].data = bytes.Clone(data[k*remotePageBytes : (k+1)*remotePageBytes])
			r.settle(p, nil)
		}
		pull := r.acquire
		fill := r.fill
		if use {
			pull = r.acquireMA19
			fill = r.fillMA19
		}
		all, owned := pull("immutable", 1, 31)
		fill("immutable", int64(len(data)), all, owned, 1)
		ma19VerifyFill(t, all, data, 1)
		if n.Load() != 4 || r.stats.PageHits.Load() != 3 || r.stats.PageMisses.Load() != 31 {
			t.Fatal("runs or counters", use, n.Load(), r.snapshot())
		}
		for _, p := range []string{"prefix/", "", "repo/data"} {
			r.cfg.Prefix = p
			for _, query := range []string{"", "partNumber=12", "key=list%2Fsample"} {
				if r.objectURL("safe-key", query) != r.objectURLMA19("safe-key", query) {
					t.Fatal("same object URL", p, query)
				}
			}
		}
	}
	TestMA19ImmutableRetry(t)
}
func TestMA19ImmutableRetry(t *testing.T) {
	data := ma19Bytes(int(24 * remotePageBytes))
	for _, use := range []bool{false, true} {
		r, n := ma19Remote(data, int(remotePageBytes*21+1))
		f := r.getInto
		if use {
			f = r.getIntoMA19
		}
		rows := make([][]byte, 24)
		for i := range rows {
			rows[i] = make([]byte, remotePageBytes)
		}
		got := []int{}
		if e := f(t.Context(), "body", int64(len(data)), 0, rows, func(i int) { got = append(got, i) }); e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(bytes.Join(rows, nil), data) || len(got) != len(rows) || n.Load() != 2 {
			t.Fatal("resume receipt", use, n.Load(), got)
		}
		for i, k := range got {
			if i != k {
				t.Fatal("duplicate or reordered published page", i, k)
			}
		}
	}
}

var ma19Sink int

func BenchmarkMA19(b *testing.B) {
	sel := os.Getenv("MA19_VARIANT") == "candidate"
	for _, n := range []int{8, 4096} {
		p := ma19Policy(n)
		r := p.resolver()
		other := p.resolverMA19()
		m := r.resolve
		if sel {
			m = other.resolve
		}
		b.Run(fmt.Sprintf("policy-%d", n), func(b *testing.B) {
			var keys, buckets []string
			for i := range 1024 {
				v := max(0, n-1024) + i
				keys = append(keys, fmt.Sprintf("unit/%04d/sub/object", v))
				buckets = append(buckets, fmt.Sprintf("b%04d", v%53))
			}
			b.ResetTimer()
			b.ReportAllocs()
			for i := range b.N {
				j := i % 1024
				ma19Sink = int(m(scopeCurrent, buckets[j], keys[j]))
			}
		})
		b.Run(fmt.Sprintf("policy-build-%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if sel {
					x := p.resolverMA19()
					ma19Sink = int(x.resolve(scopeHistory, "independent", "x"))
				} else {
					x := p.resolver()
					ma19Sink = int(x.resolve(scopeHistory, "independent", "x"))
				}
			}
		})
	}
	for _, n := range []int{128, 4096} {
		ss, st, tg, loose := ma19Pack(b, n)
		b.Run(fmt.Sprintf("classify-%d", n), func(b *testing.B) {
			m := ss.classifyPack
			if sel {
				m = ss.classifyPackMA19
			}
			b.ReportAllocs()
			for i := range b.N {
				r, e := m(st, int32(i%len(st.packs)), tg, loose)
				if e != nil {
					b.Fatal(e)
				}
				ma19Sink = r.keep + r.dead
			}
		})
		dst, rr := ma19Targets(n * 8)
		b.Run(fmt.Sprintf("targets-%d", n*8), func(b *testing.B) {
			m := ss.summarizeTargets
			if sel {
				m = ss.summarizeTargetsMA19
			}
			b.ReportAllocs()
			for range b.N {
				var r RebalanceResult
				m(rr, dst, &r)
				ma19Sink = len(r.ChunksByTarget)
			}
		})
	}
	b.Run("range", func(b *testing.B) {
		m := checkContentRange
		if sel {
			m = checkContentRangeMA19
		}
		b.ReportAllocs()
		for range b.N {
			if e := m("bytes 161872-178255/256302398", 161872, 16384, 256302398); e != nil {
				b.Fatal(e)
			}
		}
	})
	b.Run("url", func(b *testing.B) {
		r, _ := ma19Remote(nil, 0)
		m := r.objectURL
		if sel {
			m = r.objectURLMA19
		}
		b.ResetTimer()
		b.ReportAllocs()
		for range b.N {
			ma19Sink = len(m("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "partNumber=12"))
		}
	})
	for _, n := range []int64{4, 128} {
		b.Run(fmt.Sprintf("cache-hit-%d", n), func(b *testing.B) {
			r, _ := ma19Remote(nil, 0)
			pages, _ := r.acquire("body", 0, n-1)
			for _, p := range pages {
				p.data = []byte{1}
			}
			r.settle(pages, nil)
			m := r.acquire
			if sel {
				m = r.acquireMA19
			}
			b.ResetTimer()
			b.ReportAllocs()
			for range b.N {
				p, o := m("body", 0, n-1)
				ma19Sink = len(p) + len(o)
			}
		})
		b.Run(fmt.Sprintf("fill-%d", n), func(b *testing.B) {
			data := ma19Bytes(int(n * remotePageBytes))
			b.ResetTimer()
			b.ReportAllocs()
			for range b.N {
				r, _ := ma19Remote(data, 0)
				m := r.fill
				if sel {
					m = r.fillMA19
				}
				pages, owned := r.acquire("body", 0, n-1)
				m("body", int64(len(data)), pages, owned, 0)
				if pages[0].err != nil {
					b.Fatal(pages[0].err)
				}
				ma19Sink = len(pages[0].data)
			}
		})
	}
	b.Run("retry-24", func(b *testing.B) {
		data := ma19Bytes(int(24 * remotePageBytes))
		b.ResetTimer()
		b.ReportAllocs()
		for range b.N {
			r, _ := ma19Remote(data, int(remotePageBytes*21+1))
			m := r.getInto
			if sel {
				m = r.getIntoMA19
			}
			rows := make([][]byte, 24)
			for i := range rows {
				rows[i] = make([]byte, remotePageBytes)
			}
			if e := m(b.Context(), "body", int64(len(data)), 0, rows, func(int) {}); e != nil {
				b.Fatal(e)
			}
		}
	})
}
