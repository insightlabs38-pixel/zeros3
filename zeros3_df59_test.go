package main

// DF59 regressions: chunker buffer size classes, the first-chunk digest taken
// from the object digest's state, and recycling of owned segment-sink buffers
// only after their last consumer (workloads: zeros3_df59_bench_test.go).

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"testing/iotest"
)

func TestDF59BufClasses(t *testing.T) {
	last, size := bufClass(2 * cdcMaxChunkSize)
	if last != bufClassCount-1 || size != 2*cdcMaxChunkSize {
		t.Fatalf("last class %d size %d", last, size)
	}
	prev := -1
	for n := 1; n <= 2*cdcMaxChunkSize; n++ {
		i, size := bufClass(n)
		if size < n || i < prev || i < 0 || i >= bufClassCount || (n > 1<<10 && size > n+n/8) {
			t.Fatalf("n=%d: class %d size %d", n, i, size)
		}
		if j, s2 := bufClass(size); j != i || s2 != size {
			t.Fatalf("n=%d: class %d size %d is not its own class (%d %d)", n, i, size, j, s2)
		}
		prev = i
	}
}

// df59Ref is what ingestStream must report for body: the CDC chunks by the
// one-shot boundary function, their digests, the object SHA-256 and MD5.
func df59Ref(body []byte) (chunks []chunkRef, obj [32]byte, etag [16]byte) {
	chunks = []chunkRef{}
	for off := 0; off < len(body); {
		n := findCDCBoundary(body[off:])
		s := sha256.Sum256(body[off : off+n])
		chunks = append(chunks, chunkRef{SHA256: hex.EncodeToString(s[:]), Length: int64(n)})
		off += n
	}
	return chunks, sha256.Sum256(body), md5.Sum(body)
}

func df59Check(t *testing.T, s *Store, ing ingestResult, body []byte, what string) {
	t.Helper()
	chunks, obj, etag := df59Ref(body)
	if ing.size != int64(len(body)) || ing.objSHA256 != obj || ing.etagMD5 != etag || fmt.Sprint(ing.chunks) != fmt.Sprint(chunks) {
		t.Fatalf("%s: result differs from the reference (size %d/%d, %d/%d chunks)", what, ing.size, len(body), len(ing.chunks), len(chunks))
	}
	for _, c := range chunks {
		var sum [32]byte
		hex.Decode(sum[:], []byte(c.SHA256))
		if got, err := s.casRead(sum); err != nil || int64(len(got)) != c.Length {
			t.Fatalf("%s: chunk %s: %v", what, c.SHA256, err)
		}
	}
}

// TestDF59IngestDigests: every route (segment, direct pack, loose), size
// hint (exact, short, long, none), read pattern and the source-verified
// (known) first chunk yield exactly the reference identities.
func TestDF59IngestDigests(t *testing.T) {
	s, _ := newBucketStore(t)
	sizes := []int{0, 1, 4095, 4096, cdcMinChunkSize - 1, cdcMinChunkSize, 64 << 10, 200 << 10, 600 << 10, 1 << 20, 3<<20 + 17}
	for k, n := range sizes {
		body := df57Body(uint64(n)*31+uint64(k), n)
		for _, hint := range []int{n, n / 2, n + 4096, 0} {
			for _, rd := range []string{"whole", "one", "half"} {
				r := bytes.NewReader(body)
				var src io.Reader = r
				switch rd {
				case "one":
					src = iotest.OneByteReader(r)
					if n > 300<<10 {
						continue
					}
				case "half":
					src = iotest.HalfReader(r)
				}
				what := fmt.Sprintf("n=%d hint=%d %s", n, hint, rd)
				ing, err := s.ingestStream(src, true, ingestOptions{size: int64(hint)})
				if err == nil && ing.seg != nil {
					err = ing.seg.Flush()
				}
				if err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				df59Check(t, s, ing, body, what)
			}
		}
		if n == 0 {
			continue
		}
		// A source that proves its first chunk: that chunk is not hashed, so
		// the object digest must still cover it.
		first := findCDCBoundary(body)
		fs := sha256.Sum256(body[:first])
		known := func(off, l int64) ([32]byte, bool) { return fs, off == 0 && l == int64(first) }
		ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(n), known: known})
		if err == nil && ing.seg != nil {
			err = ing.seg.Flush()
		}
		if err != nil {
			t.Fatal(err)
		}
		df59Check(t, s, ing, body, fmt.Sprintf("n=%d known first", n))
	}
}

// TestDF59SegBuffersRecycledAfterCommit: an owned buffer goes back to the
// pool only after the commit that reads its views. Ingests holding
// uncommitted views run while many others of the same size class complete
// (and recycle), then commit; every stored chunk must read back exact.
func TestDF59SegBuffersRecycledAfterCommit(t *testing.T) {
	s, _ := newBucketStore(t)
	if !s.segFor(ingestOptions{size: 64 << 10}) {
		t.Fatal("small objects do not use segments on a default store")
	}
	const size = 64 << 10
	base := df57Body(5959, size)
	if _, err := s.ingestStream(bytes.NewReader(base), true, ingestOptions{size: size}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 24 {
				var body []byte
				switch i % 3 {
				case 0:
					body = df57Body(uint64(g)<<16|uint64(i), size) // novel
				case 1:
					body = base // repeat: freed before any commit
				default:
					body = df59Edit(base, g*100+i) // mixed
				}
				ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: size, overlapFlush: true})
				if err != nil {
					errs <- err
					return
				}
				if ing.seg == nil {
					errs <- fmt.Errorf("no segment sink")
					return
				}
				// Others recycle their buffers while this one's views are pending.
				for range 3 {
					other := df57Body(uint64(g)<<24|uint64(i)<<8|7, size)
					o, err := s.ingestStream(bytes.NewReader(other), true, ingestOptions{size: size})
					if err != nil {
						errs <- err
						return
					}
					if o.seg != nil {
						if err := o.seg.Flush(); err != nil {
							errs <- err
							return
						}
					}
				}
				if i%4 == 3 {
					ing.seg.Abort() // abandoned: nothing published, buffers recycled
					continue
				}
				if err := ing.seg.commitWith(); err != nil {
					errs <- err
					return
				}
				chunks, obj, _ := df59Ref(body)
				if ing.objSHA256 != obj {
					errs <- fmt.Errorf("object digest differs")
					return
				}
				for _, c := range chunks {
					var sum [32]byte
					hex.Decode(sum[:], []byte(c.SHA256))
					if _, err := s.casRead(sum); err != nil {
						errs <- fmt.Errorf("g%d i%d: %v", g, i, err)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

// TestDF59ChunkPathJoin: chunkPath equals the filepath.Join it replaced for
// any root, cleaned or not, with chunksDir set at open or computed.
func TestDF59ChunkPathJoin(t *testing.T) {
	sum := sha256.Sum256([]byte("df59"))
	h := hex.EncodeToString(sum[:])
	for _, root := range []string{"", ".", "/", "//", "a", "a/", "a//b/", "./a/../b", "../x", "/tmp/../tmp/./s", "a/b/..", "x/../.."} {
		want := filepath.Join(root, "chunks", h[0:2], h[2:4], h)
		for _, s := range []*Store{{root: root}, {root: root, chunksDir: filepath.Join(root, "chunks")}} {
			if got := s.chunkPath(sum); got != want {
				t.Fatalf("root %q: %q, want %q", root, got, want)
			}
		}
	}
}

// TestDF59PubQuiet: every claim and release moves the shard epoch; a held
// claim is reported.
func TestDF59PubQuiet(t *testing.T) {
	var r pubRegistry
	k := sha256.Sum256([]byte("k"))
	e0, q := r.quiet(k)
	if !q {
		t.Fatal("unclaimed digest reported held")
	}
	c, ok := r.tryClaim(k)
	if e1, q := r.quiet(k); !ok || q || e1 == e0 {
		t.Fatalf("claim: ok=%v quiet=%v epoch %d->%d", ok, q, e0, e1)
	}
	e1, _ := r.quiet(k)
	r.release(k, c)
	if e2, q := r.quiet(k); !q || e2 == e1 {
		t.Fatalf("release: quiet=%v epoch %d->%d", q, e1, e2)
	}
}
