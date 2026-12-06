package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var ma123BeforeRead, ma123Wait func(string, int64, int64)

func file123(t testing.TB, n int, key int64) (string, []byte) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "data.pack")
	raw := make([]byte, n)
	rand.New(rand.NewSource(key)).Read(raw)
	if err := os.WriteFile(p, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return p, raw
}
func direct123(t testing.TB, w *packWindows, p string, raw []byte, off, n int) {
	t.Helper()
	b, e := w.get(p, int64(off), int64(n))
	if off+n > len(raw) {
		if e == nil || !errors.Is(e, io.ErrUnexpectedEOF) {
			t.Fatalf("eof off=%d n=%d %v", off, n, e)
		}
		return
	}
	if e != nil || !bytes.Equal(b, raw[off:off+n]) {
		t.Fatalf("window read wrong at %d+%d: %v", off, n, e)
	}
}
func TestMA123Geometry(t *testing.T) {
	p, raw := file123(t, 6<<20, 11)
	q, alt := file123(t, 1<<20+135, 12)
	w := new(packWindows)
	r := rand.New(rand.NewSource(9231))
	cells := 0
	for i := range 330 {
		s, d := p, raw
		if i%4 == 0 {
			s, d = q, alt
		}
		u := r.Intn(len(d) + 64)
		n := []int{0, 1, 23, 4096, 65536, 131072, 170001, 262144}[r.Intn(8)]
		direct123(t, w, s, d, u, n)
		cells++
	}
	w2 := new(packWindows)
	for j := range 12 {
		u := j*384*1024 + 129901
		direct123(t, w2, p, raw, u, 262144)
	}
	sum := 0
	for _, q := range w2.wins {
		sum += cap(q.data)
	}
	fmt.Printf("WINDOW123\tretained\t%d\t%d\t%d\t%d\t%d\t%d\n", cells, len(w2.wins), sum, w2.Reads, w2.Bytes, w2.Hits)
	for _, m := range []int{0, 1, 2, 3} {
		direct123(t, w, q, alt, len(alt)-m, m+1)
	}
}
func TestMA123Parallel(t *testing.T) {
	for _, workers := range []int{2, 8, 32} {
		for _, kind := range []string{"same", "covered", "different-file", "distinct"} {
			t.Run(fmt.Sprintf("%s/%d", kind, workers), func(t *testing.T) {
				p, raw := file123(t, 6<<20, 38)
				q, alt := file123(t, 6<<20, 39)
				w := new(packWindows)
				var reads, wait atomic.Uint64
				if os.Getenv("MA123_TRACE") != "" {
					ma123BeforeRead = func(string, int64, int64) { reads.Add(1); time.Sleep(12 * time.Millisecond) }
					ma123Wait = func(string, int64, int64) { wait.Add(1) }
					t.Cleanup(func() { ma123BeforeRead, ma123Wait = nil, nil })
				}
				var wg sync.WaitGroup
				goNow := make(chan struct{})
				for i := range workers {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						<-goNow
						s, d := p, raw
						u, n := 64+i*53, 4096
						switch kind {
						case "covered":
							if i == 0 {
								n = 135000
							}
						case "different-file":
							if i%2 != 0 {
								s, d = q, alt
							}
						case "distinct":
							u = i*packWindowBytes + 317
						}
						x, e := w.get(s, int64(u), int64(n))
						if e != nil || !bytes.Equal(x, d[u:u+n]) {
							t.Errorf("shared slice %s %d: %v", kind, i, e)
						}
					}(i)
				}
				close(goNow)
				wg.Wait()
				fmt.Printf("WINDOW123\t%s\t%d\t%d\t%d\t%d\t%d\n", kind, workers, w.Reads, w.Bytes, w.Hits, wait.Load())
				if reads.Load() > 0 && int64(reads.Load()) != w.Reads {
					t.Fatal("successful physical work receipt")
				}
			})
		}
	}
}
func TestMA123FollowerEOF(t *testing.T) {
	if os.Getenv("MA123_TRACE") == "" {
		t.Skip("internal trace not installed")
	}
	p, d := file123(t, packWindowBytes-30, 68)
	w := new(packWindows)
	var first atomic.Int32
	reading := make(chan struct{})
	release := make(chan struct{})
	ma123BeforeRead = func(string, int64, int64) {
		if first.Add(1) == 1 {
			close(reading)
			<-release
		}
	}
	defer func() { ma123BeforeRead, ma123Wait = nil, nil }()
	ma123Wait = func(string, int64, int64) {}
	leader := make(chan error, 1)
	go func() { _, e := w.get(p, packWindowBytes-80, 60); leader <- e }()
	<-reading
	done := make(chan error, 1)
	go func() {
		b, e := w.get(p, packWindowBytes-80, 24)
		if e == nil && !bytes.Equal(b, d[packWindowBytes-80:packWindowBytes-56]) {
			e = fmt.Errorf("short follower bytes")
		}
		done <- e
	}()
	time.Sleep(12 * time.Millisecond)
	close(release)
	if e := <-leader; !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatal("underlying EOF", e)
	}
	if e := <-done; e != nil {
		t.Fatal("covered follower could have read its own data", e)
	}
	if w.Reads != 1 {
		t.Fatal("failed flight counted as complete", w.Reads)
	}
}
func makePacked123(t testing.TB, n int, native bool) (string, []packEntry, map[[32]byte][]byte) {
	t.Helper()
	p, e := os.CreateTemp(t.TempDir(), "actual-pack-*.pack")
	if e != nil {
		t.Fatal(e)
	}
	comp := newPackCompressor()
	comp.blockLog = 14
	comp.native = native
	b := &packBuilder{f: p, path: p.Name(), w: newPackWriter(p), off: packHeaderSize, comp: comp}
	var hdr [packHeaderSize]byte
	putPackHeader(hdr[:])
	b.w.Write(hdr[:])
	src := map[[32]byte][]byte{}
	for i := range n {
		r := rand.New(rand.NewSource(int64(i*83 + 2)))
		raw := make([]byte, 115008-i*3)
		r.Read(raw)
		for j := range raw {
			if j/8192%4 != 1 {
				raw[j] = byte((j + i) % 197)
			}
		}
		d := sha256.Sum256(raw)
		if native {
			coded, ok := comp.encodeNative(raw)
			if !ok {
				t.Fatal("scope contains no native-coded fixture")
			}
			b.addEncoded(d, len(raw), coded, packCodecNative)
		} else {
			b.Add(d, raw)
		}
		src[d] = raw
	}
	path, g, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	fi, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	rows, _, e := readPackLayout(f, fi.Size())
	if e != nil || len(rows) != len(g) {
		t.Fatal("verified index", e)
	}
	return path, g, src
}
func TestMA123Packed(t *testing.T) {
	for _, native := range []bool{false, true} {
		path, rows, src := makePacked123(t, 21, native)
		st := &packState{packs: []packInfo{{path: path}}}
		w := new(packWindows)
		var bad atomic.Int64
		var tasks int
		var wg sync.WaitGroup
		for _, r := range rows {
			if !isBlockedCodec(r.codec) {
				continue
			}
			for _, off := range []int64{0, 4001, 16383, 49201, 80031, 110000} {
				wg.Add(1)
				tasks++
				go func(q packEntry, start int64) {
					defer wg.Done()
					loc := packLoc{pack: 0, off: q.off, stored: q.stored, logical: q.logical, codec: q.codec}
					want := src[q.sha]
					b, base, e := st.readPackedSpan(q.sha, loc, start, 4096, nil, w)
					if e != nil || base > start || base+int64(len(b)) < start+4096 || !bytes.Equal(b, want[base:base+int64(len(b))]) {
						bad.Add(1)
						t.Errorf("verified pack span %x, %d: %v", q.sha[:4], start, e)
					}
				}(r, off)
			}
		}
		wg.Wait()
		if tasks < 60 || bad.Load() != 0 {
			t.Fatalf("insufficient authentic span coverage: %d / %d", tasks, bad.Load())
		}
		fmt.Printf("WINDOW123\tpack-%t\t%d\t%d\t%d\t%d\n", native, tasks, w.Reads, w.Bytes, w.Hits)
	}
}
func BenchmarkMA123Windows(b *testing.B) {
	p, raw := file123(b, 6<<20, 192)
	threads := runtime.GOMAXPROCS(0)
	for _, n := range []int{1, threads * 4} {
		b.Run(fmt.Sprintf("warm-%d", n), func(b *testing.B) {
			w := new(packWindows)
			x, e := w.get(p, 4096, 4096)
			if e != nil || !bytes.Equal(x, raw[4096:8192]) {
				b.Fatal(e)
			}
			b.ReportAllocs()
			if n == 1 {
				for b.Loop() {
					if _, e := w.get(p, 4096, 4096); e != nil {
						panic(e)
					}
				}
			} else {
				b.SetParallelism(4)
				b.RunParallel(func(g *testing.PB) {
					for g.Next() {
						if _, e := w.get(p, 4096, 4096); e != nil {
							panic(e)
						}
					}
				})
			}
		})
	}
}

func TestMA123CrossGeometry(t *testing.T) {
	if os.Getenv("MA123_TRACE") == "" {
		t.Skip("internal trace not installed")
	}
	p, d := file123(t, 2<<20, 89)
	w := new(packWindows)
	leaderInRead, followerReady, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	ma123BeforeRead = func(path string, lo, hi int64) {
		if hi > packWindowBytes {
			close(leaderInRead)
			<-release
		} else {
			close(followerReady)
		}
	}
	ma123Wait = func(string, int64, int64) { close(followerReady) }
	defer func() { ma123BeforeRead, ma123Wait = nil, nil }()
	var wg sync.WaitGroup
	check := func(o, n int) {
		defer wg.Done()
		x, e := w.get(p, int64(o), int64(n))
		if e != nil || !bytes.Equal(x, d[o:o+n]) {
			t.Errorf("compatible window at %d size %d: %v", o, n, e)
		}
	}
	wg.Add(1)
	go check(512, 180000)
	<-leaderInRead
	wg.Add(1)
	go check(4167, 4096)
	<-followerReady
	close(release)
	wg.Wait()
	fmt.Printf("WINDOW123\tcompat-leader\t2\t%d\t%d\t%d\n", w.Reads, w.Bytes, w.Hits)
}
func TestMA123RetentionReuse(t *testing.T) {
	p, d := file123(t, 4<<20, 123)
	w := new(packWindows)
	for i := range 4 {
		for _, o := range []int{95000, 489000, 920000} {
			b, e := w.get(p, int64(o), 240000)
			if e != nil || !bytes.Equal(b, d[o:o+240000]) {
				t.Fatalf("wide reuse %d: %v", i, e)
			}
		}
	}
	x := 0
	for _, q := range w.wins {
		x += cap(q.data)
	}
	fmt.Printf("WINDOW123\twide-repeat\t12\t%d\t%d\t%d\t%d\n", w.Reads, w.Bytes, w.Hits, x)
}
func BenchmarkMA123ColdWindows(b *testing.B) {
	p, _ := file123(b, 1<<20, 53)
	b.ReportAllocs()
	for b.Loop() {
		w := new(packWindows)
		if x, e := w.get(p, 4097, 4096); e != nil || len(x) != 4096 {
			b.Fatal(e)
		}
	}
}
