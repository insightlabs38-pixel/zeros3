package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma3461Source(t *testing.T, p string, cmake bool) map[string][]byte {
	t.Helper()
	f, e := os.Open(p)
	mustOK(t, e)
	defer f.Close()
	gz, e := gzip.NewReader(f)
	mustOK(t, e)
	defer gz.Close()
	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		_, n, ok := strings.Cut(h.Name, "/")
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 4<<10 || h.Size > 96<<10 {
			continue
		}
		if cmake {
			if !strings.HasPrefix(n, "Source/") || !strings.HasSuffix(n, ".cxx") {
				continue
			}
		} else if !strings.HasPrefix(n, "lib/") || !strings.HasSuffix(n, ".c") {
			continue
		}
		b, e := io.ReadAll(io.LimitReader(tr, h.Size+1))
		mustOK(t, e)
		if int64(len(b)) != h.Size {
			t.Fatal("incomplete archive member")
		}
		out[n] = b
	}
	return out
}
func ma3461CPU(t *testing.T) int64 {
	t.Helper()
	var usage syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &usage))
	return usage.Utime.Nano() + usage.Stime.Nano()
}
func TestMA3481WholePricingReuse(t *testing.T) {
	useProductionLayout(t)
	defer ma3461Portfolio.Store(false)
	defer ma3481PriceOnly.Store(false)
	maxPaths, rounds := 24, 4
	if os.Getenv("MA3481_RACE") == "1" {
		maxPaths, rounds = 12, 2
	}
	for _, cmake := range []bool{false, true} {
		t.Run(fmt.Sprint(cmake), func(t *testing.T) {
			var names []string
			for i := 19; i <= 24; i++ {
				names = append(names, fmt.Sprintf("curl-8.%d.0.tar.gz", i))
			}
			dir := os.Getenv("MA3481_CURL")
			if cmake {
				dir = os.Getenv("MA3481_CMAKE")
				names = []string{"cmake-4.2.3.tar.gz", "cmake-4.3.5.tar.gz", "cmake-4.3.6.tar.gz"}
			}
			var corpus []map[string][]byte
			for _, name := range names {
				corpus = append(corpus, ma3461Source(t, filepath.Join(dir, name), cmake))
			}
			var common []string
			for key := range corpus[0] {
				ok := true
				for _, version := range corpus {
					if version[key] == nil {
						ok = false
						break
					}
				}
				if ok {
					common = append(common, key)
				}
			}
			slices.Sort(common)
			if len(common) < maxPaths {
				t.Fatal("native shared-path roster too small")
			}
			seen := map[[32]byte]bool{}
			body := map[string][]byte{}
			var keys []string
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			stride := max(1, len(common)/maxPaths)
			for ver, version := range corpus {
				limit := 0
				for i := 0; i < len(common) && limit < maxPaths; i += stride {
					name := common[i]
					limit++
					b := version[name]
					sha := sha256.Sum256(b)
					if seen[sha] {
						continue
					}
					seen[sha] = true
					k := fmt.Sprintf("v%02d/%s", ver, name)
					_, e := s.PutObject("b", k, b, "application/octet-stream", nil)
					mustOK(t, e)
					body[k] = b
					keys = append(keys, k)
				}
			}
			if len(keys) < maxPaths {
				t.Fatal("native distinct inventory unexpectedly small")
			}
			namespace := nsDump(t, s)
			pol := AuthPolicy{AllowDelta: true, Strategy: "forced", Candidates: 4, Order: "oldest", Workers: 2}
			ma3461Portfolio.Store(true)
			ma3481PriceOnly.Store(false)
			ref, e := s.AuthorityMigrate(pol)
			mustOK(t, e)
			if len(ref.Plans) != len(keys) {
				t.Fatalf("plans=%d keys=%d", len(ref.Plans), len(keys))
			}
			for r := 0; r < rounds; r++ {
				for _, arm := range []int{r % 2, 1 - r%2} {
					ma3481PriceOnly.Store(arm != 0)
					ma3481Constructions.Store(0)
					ma3461Queries.Store(0)
					ma3461Broad.Store(0)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma3461CPU(t)
					st := time.Now()
					got, e := s.AuthorityMigrate(pol)
					mustOK(t, e)
					ns := time.Since(st).Nanoseconds()
					cpu = ma3461CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(got.Plans, ref.Plans) || got.CDCBytes != ref.CDCBytes || got.AddedBytes != ref.AddedBytes || nsDump(t, s) != namespace {
						t.Fatal("ranking changed selected delta plan, bytes or live namespace")
					}
					t.Logf("MA3481 price cmake=%t objects=%d round=%d mode=%d ns=%d cpuNS=%d bytes=%d queries=%d broad=%d constructors=%d", cmake, len(keys), r, arm, ns, cpu, b.TotalAlloc-a.TotalAlloc, ma3461Queries.Load(), ma3461Broad.Load(), ma3481Constructions.Load())
				}
			}
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			const region = "us-east-1"
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			for i := 0; i < len(keys); i += max(1, len(keys)/16) {
				key := keys[i]
				got := getSyncObjectBytes(t, ts, creds, region, "b", key)
				if !bytes.Equal(got, body[key]) {
					t.Fatal("dry plan changed a signed source object")
				}
			}
		})
	}
	t.Log("MA3481 exact: unchanged whole native delta plans and signed objects on curl and CMake")
}

func TestMA3481PricingCodecState(t *testing.T) {
	for _, size := range []int{0, 1, 7, 32, 4095, 4096, 4097, 8192, 32767, 32768, 65535, 65536, 131072, 256 << 10} {
		for i := 0; i < 8; i++ {
			data := genRandomBytes(int64(348100+i), size)
			if i%3 == 0 {
				for j := range data {
					data[j] = byte(j % 47)
				}
			}
			if i%3 == 1 {
				copy(data[len(data)/2:], bytes.Repeat([]byte("periodic."), len(data)/9+1))
			}
			want, _ := newPackCompressor().encode(data)
			if got := packPriceLen(data); got != int64(len(want)) {
				t.Fatalf("pack price exact size=%d case=%d got=%d want=%d", size, i, got, len(want))
			}
		}
	}

	defer ma3481PriceOnly.Store(false)
	ma3481PriceOnly.Store(true)
	if got := (&authMigrator{pol: AuthPolicy{PriceCurrentStorage: true}}).ma3481PricingCodec(); got != nil {
		t.Fatal("current-storage path created compressor")
	}
	t.Run("applied-and-replayed", TestAuthorityPlannerReusesPlansAndReverts)
	t.Run("corruption-refused", TestAuthorityPlanCacheNeverHidesPhysicalCorruption)
	t.Log("MA3481 exact: exact writer and derived counting prices across 112 boundary cases, raw pricing and genuine cache/apply paths")
}

func TestMA3481RawPricingCost(t *testing.T) {
	for _, size := range []int{4 << 10, 64 << 10, 256 << 10} {
		for _, overfit := range []bool{false, true} {
			data := genRandomBytes(int64(3481481+size), size)
			if overfit {
				for i := range data {
					data[i] = byte(i % 97)
				}
			}
			wire, _ := newPackCompressor().encode(data)
			want := len(wire)
			rounds, runs := 4, 12
			if os.Getenv("MA3481_RACE") == "1" {
				rounds, runs = 1, 3
			}
			for r := 0; r < rounds; r++ {
				for _, arm := range []int{r % 2, 1 - r%2} {
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					total := 0
					for n := 0; n < runs; n++ {
						if arm == 1 {
							total += int(packPriceLen(data))
						} else {
							wire, _ := newPackCompressor().encode(data)
							total += len(wire)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					if total != runs*want {
						t.Fatal("price changed in size/entropy control")
					}
					t.Logf("MA3481 scalar size=%d repetitive=%t r=%d mode=%d ns=%d alloc=%d raw=%t", size, overfit, r, arm, ns, b.TotalAlloc-a.TotalAlloc, want == size)
				}
			}
		}
	}
	t.Log("MA3481 exact price timing controls across eligible and raw-fallback shapes")
}
