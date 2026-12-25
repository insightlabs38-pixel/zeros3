package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type graph267Event struct {
	sum     [32]byte
	n, sign int64
	t       tier
}
type graph267Delta struct {
	net, n int64
	dt     tierDelta
}
type graph267Ordinal struct {
	index  map[[32]byte]int
	values []graph267Delta
}

func graph267Pointer(events []graph267Event) map[[32]byte]*graph267Delta {
	m := map[[32]byte]*graph267Delta{}
	for _, v := range events {
		e := m[v.sum]
		if e == nil {
			e = &graph267Delta{n: v.n}
			m[v.sum] = e
		} else if e.n != v.n {
			panic("valid length mismatch")
		}
		e.net += v.sign
		e.dt[v.t] += v.sign
	}
	return m
}
func graph267Value(events []graph267Event) map[[32]byte]graph267Delta {
	m := map[[32]byte]graph267Delta{}
	for _, v := range events {
		e, ok := m[v.sum]
		if !ok {
			e.n = v.n
		} else if e.n != v.n {
			panic("valid length mismatch")
		}
		e.net += v.sign
		e.dt[v.t] += v.sign
		m[v.sum] = e
	}
	return m
}
func graph267Indexed(events []graph267Event) graph267Ordinal {
	m := graph267Ordinal{index: map[[32]byte]int{}}
	for _, v := range events {
		i, ok := m.index[v.sum]
		if !ok {
			i = len(m.values)
			m.index[v.sum] = i
			m.values = append(m.values, graph267Delta{n: v.n})
		}
		e := &m.values[i]
		if e.n != v.n {
			panic("valid length mismatch")
		}
		e.net += v.sign
		e.dt[v.t] += v.sign
	}
	return m
}
func graph267Append(v *reachManifest, sign int64, t tier, out []graph267Event) []graph267Event {
	var prev int64
	for i, end := range v.ends {
		out = append(out, graph267Event{[32]byte(v.sums[i*32 : i*32+32]), end - prev, sign, t})
		prev = end
	}
	for _, x := range v.nodes {
		out = append(out, graph267Event{x.sum, x.n, sign, t})
	}
	return out
}

// Same pointer map semantics; only the ownership of new delta cells changes.
func graph268Arena(events []graph267Event, mode int) map[[32]byte]*graph267Delta {
	m := map[[32]byte]*graph267Delta{}
	var slab []graph267Delta
	next := mode
	if mode == 0 {
		next = 8
	}
	for _, v := range events {
		e := m[v.sum]
		if e == nil {
			if len(slab) == 0 {
				slab = make([]graph267Delta, next)
				if mode == 0 {
					next = min(256, next*4)
				}
			}
			e = &slab[0]
			slab = slab[1:]
			*e = graph267Delta{n: v.n}
			m[v.sum] = e
		} else if e.n != v.n {
			panic("valid length mismatch")
		}
		e.net += v.sign
		e.dt[v.t] += v.sign
	}
	return m
}
func graph267Panel(t *testing.T, family string, roots []*reachManifest) {
	t.Helper()
	for _, mix := range []bool{false, true} {
		var events []graph267Event
		for i, v := range roots {
			sign := int64(1)
			if i%2 == 0 {
				sign = -1
			}
			tier := tierHot
			if mix {
				switch i % 3 {
				case 0:
					tier = tierCold
				case 1:
					tier = tierWarm
				}
			}
			events = graph267Append(v, sign, tier, events)
		}
		stock := graph267Pointer(events)
		for _, mode := range []int{0, 32, 128, 256} {
			got := graph268Arena(events, mode)
			if !reflect.DeepEqual(stock, got) {
				t.Fatal("exact native delta cells")
			}
		}
		t.Logf("family=%s tier_mix=%t roots=%d events=%d distinct=%d", family, mix, len(roots), len(events), len(stock))
		modes := []int{-1, 0, 32, 128, 256}
		for rep := 0; rep < 4; rep++ {
			for j := range modes {
				mode := modes[(rep+j)%len(modes)]
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for i := 0; i < 64; i++ {
					var v map[[32]byte]*graph267Delta
					if mode < 0 {
						v = graph267Pointer(events)
					} else {
						v = graph268Arena(events, mode)
					}
					runtime.KeepAlive(v)
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&b)
				t.Logf("family=%s tier_mix=%t rep=%d mode=%d time=%s alloc=%d objects=%d", family, mix, rep, mode, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
}
func TestBacklogGraph268Arena(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, v := range []struct {
		path string
		size int
	}{
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20},
	} {
		t.Run(filepath.Base(v.path), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, v.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, v.size)
			for off := 0; off < len(body); {
				off += copy(body[off:], raw)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			var roots []*reachManifest
			for i := 0; i < 24; i++ {
				v := s.analyzeManifest(ent.manifestUUID, ent.manifestSHA256, nil)
				if !v.ok {
					t.Fatal(v.issues)
				}
				roots = append(roots, v)
				extra := raw[i*1024 : (i+1)*1024]
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
			}
			graph267Panel(t, filepath.Base(v.path), roots)
		})
	}
	t.Run("three-release-native-ELF", func(t *testing.T) {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		var roots []*reachManifest
		for i, sha := range []string{"410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e", "f6020da0439d4ae0cfb017bd66b943afba88cefd"} {
			body, e := os.ReadFile(filepath.Join(root, "exe71", sha, "zeros3"))
			if e != nil {
				t.Fatal(e)
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: fmt.Sprint(i), size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			v := s.analyzeManifest(ent.manifestUUID, ent.manifestSHA256, nil)
			if !v.ok {
				t.Fatal(v.issues)
			}
			roots = append(roots, v)
		}
		graph267Panel(t, "three-release-native-ELF", roots)
	})
}
