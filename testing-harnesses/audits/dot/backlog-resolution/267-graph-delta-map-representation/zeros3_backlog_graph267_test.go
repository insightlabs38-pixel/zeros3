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
		a, b, c := graph267Pointer(events), graph267Value(events), graph267Indexed(events)
		if len(a) != len(b) || len(a) != len(c.index) {
			t.Fatal("exact key count")
		}
		for k, v := range a {
			if !reflect.DeepEqual(*v, b[k]) || !reflect.DeepEqual(*v, c.values[c.index[k]]) {
				t.Fatal("exact signed data")
			}
		}
		t.Logf("family=%s tier_mix=%t roots=%d events=%d distinct=%d", family, mix, len(roots), len(events), len(a))
		for rep := 0; rep < 4; rep++ {
			for _, mode := range []int{rep % 3, (rep + 1) % 3, (rep + 2) % 3} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for i := 0; i < 64; i++ {
					switch mode {
					case 0:
						v := graph267Pointer(events)
						runtime.KeepAlive(v)
					case 1:
						v := graph267Value(events)
						runtime.KeepAlive(v)
					case 2:
						v := graph267Indexed(events)
						runtime.KeepAlive(v)
					}
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&b)
				t.Logf("family=%s tier_mix=%t rep=%d mode=%d time=%s alloc=%d objects=%d", family, mix, rep, mode, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
}
func TestBacklogGraph267DeltaTables(t *testing.T) {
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
