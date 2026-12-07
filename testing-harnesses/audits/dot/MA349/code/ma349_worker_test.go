package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma349Make(t testing.TB, n, dup int) (string, []packEntry) {
	t.Helper()
	path, es, id := ma347Pack(t, n, dup)
	canon := filepath.Join(filepath.Dir(path), fmt.Sprintf("%x.pack", id))
	if e := os.Rename(path, canon); e != nil {
		t.Fatal(e)
	}
	return canon, es
}
func TestMA349ExactWorkerReuse(t *testing.T) {
	var w packIndexWorker
	for _, n := range []int{0, 64, 255, 256, 4096, 4097, 65536, 92} {
		p, es := ma349Make(t, n, -1)
		dst := make([]locRec, n)
		inf, lo, hi, e := w.load(p, dst, 5, tierWarm)
		if e != nil || lo != 0 || hi != n || inf.records != n {
			t.Fatal(n, lo, hi, e)
		}
		for i := range es {
			if want := mkLocRec(&es[i], 5, tierWarm); dst[i] != want {
				t.Fatal(n, i)
			}
		}
		if n > 0 {
			if _, _, _, e := w.load(p, dst[:n-1], 5, tierWarm); e == nil || !strings.Contains(e.Error(), "changed while the store opened") {
				t.Fatal("bad hint", n, e)
			}
		}
		if n > 1 {
			p, _ := ma349Make(t, n, n-1)
			if _, _, _, e := w.load(p, dst, 5, tierWarm); e == nil || !strings.HasPrefix(e.Error(), fmt.Sprintf("pack: index entry %d repeats chunk ", n-1)) {
				t.Fatal("duplicate", n, e)
			}
		}
	}
}

var ma349Worker packIndexWorker
var ma349Info packInfo

func BenchmarkMA349Worker(b *testing.B) {
	for _, n := range []int{255, 256, 4096, 4097, 65536} {
		path, _ := ma349Make(b, n, -1)
		ma349Bench(b, fmt.Sprint(n), path, n)
	}
	if path := os.Getenv("MA347_NATIVE_PACK"); path != "" {
		ma349Bench(b, "native", path, 65536)
	}
}
func ma349Bench(b *testing.B, name, path string, n int) {
	dst := make([]locRec, n)
	for _, mode := range []string{"first-pack", "reused-worker"} {
		b.Run(name+"/"+mode, func(b *testing.B) {
			b.ReportAllocs()
			var reused packIndexWorker
			for b.Loop() {
				w := &reused
				if mode == "first-pack" {
					w = &packIndexWorker{}
				}
				info, _, hi, e := w.load(path, dst, 7, tierHot)
				if e != nil || hi != n {
					b.Fatal(e, hi, n)
				}
				ma349Info = info
			}
			ma349Worker = reused
		})
	}
}
func BenchmarkMA349NativeOpen(b *testing.B) {
	dir := os.Getenv("MA349_SIGNED_FIXTURE")
	if dir == "" {
		return
	}
	b.ReportAllocs()
	for b.Loop() {
		s, e := openStoreWith(dir, false, true, false)
		if e != nil {
			b.Fatal(e)
		}
		if st := s.packSnap(); len(st.packs) != 1 || st.packs[0].records != 65536 {
			s.Close()
			b.Fatal("expected native packed reader")
		}
		if e = s.Close(); e != nil {
			b.Fatal(e)
		}
	}
}
