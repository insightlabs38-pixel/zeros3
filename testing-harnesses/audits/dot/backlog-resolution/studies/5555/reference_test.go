package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type page5555 struct {
	key         string
	raw         []byte
	hash        [32]byte
	first, last adjEnt
}

func fullKey5555(e *adjEnt) string { return adjPlace(e, 3) + e.key }
func stock5555(t *testing.T, l []adjEnt) []page5555 {
	t.Helper()
	var out []page5555
	_, e := adjPack(adjOf(l), false, 0, func(k string, b []byte) error {
		out = append(out, page5555{key: k, raw: b, hash: sha256.Sum256(b)})
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func radix5555(t *testing.T, l []adjEnt, target int) []page5555 {
	t.Helper()
	var out []page5555
	keys := make([]string, len(l))
	for i := range l {
		keys[i] = fullKey5555(&l[i])
		if i > 0 && keys[i] <= keys[i-1] {
			t.Fatal("tuple order")
		}
	}
	var visit func(int, int)
	visit = func(a, b int) {
		raw := adjEncode(l[a:b], false, 0)
		if len(raw) <= target || b-a == 1 {
			place := ""
			if a > 0 {
				var ok bool
				place, ok = adjBetween(&l[a-1], &l[a])
				if !ok {
					t.Fatal("separator")
				}
			}
			out = append(out, page5555{key: place, raw: raw, hash: sha256.Sum256(raw)})
			return
		}
		x, y := keys[a], keys[b-1]
		p := 0
		for p < min(len(x), len(y)) && x[p] == y[p] {
			p++
		}
		if p >= min(len(x), len(y)) {
			t.Fatal("key prefix")
		}
		mask := byte(1 << (bits.Len8(x[p]^y[p]) - 1))
		if x[p]&mask != 0 || y[p]&mask == 0 {
			t.Fatal("radix order")
		}
		k, _ := slices.BinarySearchFunc(keys[a:b], byte(1), func(s string, _ byte) int {
			if s[p]&mask == 0 {
				return -1
			}
			return 1
		})
		k += a
		if k <= a || k >= b {
			t.Fatal("radix split")
		}
		visit(a, k)
		visit(k, b)
	}
	if len(l) > 0 {
		visit(0, len(l))
	}
	return out
}
func prove5555(t *testing.T, l []adjEnt, p []page5555) {
	t.Helper()
	at := 0
	x := &AdjReader{}
	for i := range p {
		pg := &p[i]
		d, e := adjPageOf(pg.raw, false, 0)
		if e != nil {
			t.Fatal("parse", e)
		}
		a, e := x.ents(d)
		if e != nil || len(a) == 0 || at+len(a) > len(l) {
			t.Fatal("decode", e)
		}
		for j, v := range a {
			if adjCmp(&v, &l[at+j]) != 0 || v.op != l[at+j].op || v.inc != l[at+j].inc {
				t.Fatal("page identity", i, j)
			}
		}
		pg.first, pg.last = a[0], a[len(a)-1]
		if i > 0 && pg.key <= p[i-1].key {
			t.Fatal("page order")
		}
		at += len(a)
	}
	if at != len(l) {
		t.Fatal("complete coverage", at, len(l))
	}
}
func digest5555(p []page5555) [32]byte {
	h := sha256.New()
	for _, x := range p {
		var n [4]byte
		binary.LittleEndian.PutUint32(n[:], uint32(len(x.key)))
		h.Write(n[:])
		h.Write([]byte(x.key))
		h.Write(x.hash[:])
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
func stats5555(t *testing.T, l []adjEnt, p []page5555, old map[[32]byte]bool, queries []int) (total, reused, lookup, keys int) {
	t.Helper()
	for _, x := range p {
		total += len(x.raw)
		keys += len(x.key)
		if old[x.hash] {
			reused += len(x.raw)
		}
	}
	for _, i := range queries {
		k := fullKey5555(&l[i])
		j, _ := slices.BinarySearchFunc(p, k, func(x page5555, k string) int { return strings.Compare(x.key, k) })
		if j == len(p) || p[j].key > k {
			j--
		}
		if j < 0 || adjCmp(&p[j].first, &l[i]) > 0 || adjCmp(&p[j].last, &l[i]) < 0 {
			t.Fatal("point page selection")
		}
		lookup += len(p[j].raw)
	}
	return
}
func load5555(t *testing.T, path string, dir int) []adjEnt {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var out []adjEnt
	for sc.Scan() {
		s := sc.Text()
		if s == "" || s[0] == '#' {
			continue
		}
		fs := strings.Fields(s)
		if len(fs) != 3 {
			t.Fatal("source triple")
		}
		a, e := strconv.ParseUint(fs[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		b, e := strconv.ParseUint(fs[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		label, e := strconv.ParseInt(fs[2], 10, 32)
		if e != nil || label < -1 || label > 2 {
			t.Fatal("label", e)
		}
		l := uint32(label + 2)
		k := binary.BigEndian.AppendUint64(nil, a)
		k = binary.BigEndian.AppendUint64(k, b)
		k = binary.BigEndian.AppendUint32(k, l)
		if dir == 1 {
			a, b = b, a
		}
		out = append(out, adjEnt{a: a, b: b, label: l, key: string(k), op: adjAdded})
	}
	if sc.Err() != nil {
		t.Fatal(sc.Err())
	}
	slices.SortFunc(out, func(a, b adjEnt) int { return adjCmp(&a, &b) })
	return slices.CompactFunc(out, func(a, b adjEnt) bool { return adjCmp(&a, &b) == 0 })
}
func TestNativeCanonicalAdj5555(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZS_CAIDA5555"), "*.txt"))
	if e != nil || len(files) != 14 {
		t.Fatal("fixtures", len(files), e)
	}
	for dir := 0; dir < 2; dir++ {
		var target int
		old := make([]map[[32]byte]bool, 4)
		for i, path := range files {
			if i == 7 {
				for k := range old {
					old[k] = nil
				}
			}
			l := load5555(t, path, dir)
			if len(l) < 10000 {
				t.Fatal("source rows")
			}
			at := time.Now()
			stock := stock5555(t, l)
			stockNS := time.Since(at).Nanoseconds()
			prove5555(t, l, stock)
			if i == 0 {
				var sizes []int
				for _, p := range stock {
					sizes = append(sizes, len(p.raw))
				}
				slices.Sort(sizes)
				target = sizes[len(sizes)/2]
			}
			rng := rand.New(rand.NewPCG(5555, uint64(i*2+dir)))
			q := make([]int, 256)
			for j := range q {
				q[j] = rng.IntN(len(l))
			}
			for variant := 0; variant < 4; variant++ {
				p := stock
				ns := stockNS
				w := 0
				if variant > 0 {
					if variant == 1 {
						w = max(256, target/2)
					} else if variant == 2 {
						w = target
					} else {
						w = target * 2
					}
					at = time.Now()
					p = radix5555(t, l, w)
					ns = time.Since(at).Nanoseconds()
					prove5555(t, l, p)
				}
				total, reused, lookup, kbytes := stats5555(t, l, p, old[variant], q)
				set := map[[32]byte]bool{}
				for _, x := range p {
					set[x.hash] = true
				}
				old[variant] = set
				if i == 0 || i == 7 || i == 13 {
					var shuffled []adjEnt = append([]adjEnt(nil), l...)
					rng.Shuffle(len(shuffled), func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })
					slices.SortFunc(shuffled, func(a, b adjEnt) int { return adjCmp(&a, &b) })
					var check []page5555
					if variant == 0 {
						check = stock5555(t, shuffled)
					} else {
						check = radix5555(t, shuffled, w)
					}
					if digest5555(p) != digest5555(check) {
						t.Fatal("canonical input order")
					}
				}
				t.Logf("dir%d revision%s variant%d target%d rows%d pages%d data%d keys%d reused%d lookup%d ns%d digest%x", dir, filepath.Base(path), variant, w, len(l), len(p), total, kbytes, reused, lookup, ns, digest5555(p))
			}
		}
	}
}
