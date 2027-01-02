package main

import (
	"bufio"
	"bytes"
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

type edge5562 struct {
	a, b uint64
	typ  uint64
}

func id5562(b []byte, x uint64) []byte {
	n := (bits.Len64(x) + 7) / 8
	b = append(b, byte(0x20+n))
	for n--; n >= 0; n-- {
		b = append(b, byte(x>>(8*n)))
	}
	return b
}
func take5562(b []byte) (uint64, []byte, bool) {
	if len(b) == 0 || b[0] < 0x20 || b[0] > 0x28 {
		return 0, nil, false
	}
	n := int(b[0] - 0x20)
	if len(b) <= n || n > 0 && b[1] == 0 {
		return 0, nil, false
	}
	var v uint64
	for _, x := range b[1 : 1+n] {
		v = v<<8 | uint64(x)
	}
	return v, b[n+1:], true
}
func val5562(e edge5562) []byte { return id5562(id5562(id5562(nil, e.a), e.typ), e.b) }
func getEdge5562(b []byte) (edge5562, bool) {
	a, b, ok := take5562(b)
	if !ok {
		return edge5562{}, false
	}
	t, b, ok := take5562(b)
	if !ok {
		return edge5562{}, false
	}
	c, b, ok := take5562(b)
	return edge5562{a, c, t}, ok && len(b) == 0 && t > 0 && t <= 4
}
func read5562(p string) []edge5562 {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	var out []edge5562
	m := map[edge5562]bool{}
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		a := strings.Fields(v)
		if len(a) != 3 {
			panic(v)
		}
		x, e := strconv.ParseUint(a[0], 10, 64)
		if e != nil {
			panic(e)
		}
		y, e := strconv.ParseUint(a[1], 10, 64)
		if e != nil {
			panic(e)
		}
		z, e := strconv.ParseInt(a[2], 10, 64)
		if e != nil || z < -1 || z > 2 {
			panic(v)
		}
		k := edge5562{x, y, uint64(z + 2)}
		if m[k] {
			panic("duplicate")
		}
		m[k] = true
		out = append(out, k)
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	return out
}

// Fixed widths per block, independently for each endpoint and type. The
// bitmap maps stable IDs to a compact ordinal; each endpoint uses an unsigned
// minimum-relative delta; full native triple is recovered without scanning.
func fixed5562(rows map[uint64]edge5562, base uint64, n int) []byte {
	mask := make([]byte, n/8)
	var v []edge5562
	var minA, minB uint64 = ^uint64(0), ^uint64(0)
	var maxA, maxB uint64
	for i := 0; i < n; i++ {
		if e, ok := rows[base+uint64(i)]; ok {
			mask[i/8] |= 1 << uint(i%8)
			v = append(v, e)
			minA = min(minA, e.a)
			maxA = max(maxA, e.a)
			minB = min(minB, e.b)
			maxB = max(maxB, e.b)
		}
	}
	if len(v) == 0 {
		return nil
	}
	wa, wb := bits.Len64(maxA-minA), bits.Len64(maxB-minB)
	stride := wa + wb + 2
	raw := make([]byte, (len(v)*stride+7)/8)
	pos := 0
	put := func(x uint64, k int) {
		for j := 0; j < k; j++ {
			if x&(uint64(1)<<uint(j)) != 0 {
				raw[pos/8] |= 1 << uint(pos%8)
			}
			pos++
		}
	}
	for _, e := range v {
		put(e.a-minA, wa)
		put(e.b-minB, wb)
		put(e.typ-1, 2)
	}
	out := append(mask, byte(wa), byte(wb))
	out = id5562(id5562(out, minA), minB)
	return append(out, raw...)
}
func fixedFind5562(raw []byte, n, at int) (edge5562, bool) {
	if len(raw) == 0 {
		return edge5562{}, false
	}
	if len(raw) < n/8+2 || at < 0 || at >= n {
		panic("fixed5562 bounds")
	}
	mask := raw[:n/8]
	if mask[at/8]&(1<<uint(at%8)) == 0 {
		return edge5562{}, false
	}
	rank, count := 0, 0
	for i, b := range mask {
		c := bits.OnesCount8(b)
		count += c
		if i < at/8 {
			rank += c
		} else if i == at/8 {
			rank += bits.OnesCount8(b & byte((1<<uint(at%8))-1))
		}
	}
	wa, wb := int(raw[n/8]), int(raw[n/8+1])
	if wa > 64 || wb > 64 {
		panic("width")
	}
	a, rest, ok := take5562(raw[n/8+2:])
	if !ok {
		panic("min a")
	}
	b, rest, ok := take5562(rest)
	if !ok {
		panic("min b")
	}
	stride := wa + wb + 2
	if len(rest) != (count*stride+7)/8 {
		panic("fixed5562 extent")
	}
	pos := rank * stride
	get := func(k int) uint64 {
		var v uint64
		for j := 0; j < k; j++ {
			if rest[pos/8]&(1<<uint(pos%8)) != 0 {
				v |= uint64(1) << uint(j)
			}
			pos++
		}
		return v
	}
	da, db, typ := get(wa), get(wb), get(2)+1
	if da > ^uint64(0)-a || db > ^uint64(0)-b {
		panic("delta overflow")
	}
	return edge5562{a + da, b + db, typ}, true
}

type nativePlace5562 struct {
	total, unique int64
	seen          map[[32]byte]bool
	pages         map[[32]byte]*ftNode
}

func (c *nativePlace5562) charge(rd *RecordsReader, k string) (int64, error) {
	ref := rd.root.tree
	var value int64
	for ref.n > 0 {
		c.total += int64(ref.n)
		if !c.seen[ref.sum] {
			c.unique += int64(ref.n)
			c.seen[ref.sum] = true
		}
		x := c.pages[ref.sum]
		if x == nil {
			raw, e := rd.s.volLoad(ref, nil)
			if e != nil {
				return 0, e
			}
			x, e = recMap.parse(raw, ref.level)
			if e != nil {
				return 0, e
			}
			c.pages[ref.sum] = x
		}
		if len(x.keys) == 0 {
			return 0, fmt.Errorf("empty nonempty tree")
		}
		if x.kids != nil {
			if k < x.keys[0] {
				return 0, nil
			}
			ref = x.kids[x.at(k)]
			continue
		}
		at, ok := slices.BinarySearch(x.keys, k)
		if !ok {
			return 0, nil
		}
		v, e := recDecode(x.vals[at])
		if e != nil {
			return 0, e
		}
		for _, p := range v.chunks {
			c.total += p.n
			if !c.seen[p.sum] {
				c.unique += p.n
				c.seen[p.sum] = true
			}
		}
		value = v.length()
		break
	}
	return value, nil
}
func verify5562(t *testing.T, rd *RecordsReader, rows map[uint64]edge5562, n int, next uint64, want map[uint64][]byte) {
	t.Helper()
	seen := map[uint64]bool{}
	var count int
	for after := ""; ; {
		more, e := rd.Scan(RecordsScan{Prefix: gphPartPlace, After: after, Values: true, Limit: 32768}, func(r Record) error {
			group, rest, ok := gphTakeID(r.Key[1:])
			if !ok || rest != "" || seen[group] || !bytes.Equal(r.Value, want[group]) {
				return fmt.Errorf("record identity")
			}
			seen[group] = true
			for j := 0; j < n; j++ {
				i := group*uint64(n) + uint64(j)
				v, ok := rows[i]
				var got edge5562
				var have bool
				if n == 1 {
					got, have = getEdge5562(r.Value)
				} else {
					got, have = fixedFind5562(r.Value, n, j)
				}
				if i >= next && have || have != ok || have && got != v {
					return fmt.Errorf("decoded record identity %d", i)
				}
				if have {
					count++
				}
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		if more == "" {
			break
		}
		if more <= after {
			t.Fatal("scan progress")
		}
		after = more
	}
	if count != len(rows) || len(seen) != len(want) {
		t.Fatal("full native rows", count, len(rows), len(seen), len(want))
	}
}
func TestNativePlaceBlocks5562(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("ZS_CAIDA5555"), "*.txt"))
	if e != nil || len(paths) != 14 {
		t.Fatal("14 windows", e)
	}
	slices.Sort(paths)
	for _, n := range []int{1, 8, 16, 32} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			r, e := s.RecordsCreate("DF260 independent place mapping layout")
			if e != nil {
				t.Fatal(e)
			}
			old := map[edge5562]uint64{}
			prev := map[uint64][]byte{}
			next := uint64(0)
			rng := rand.New(rand.NewPCG(5559, 92))
			var firstGen uint64
			var firstRows map[uint64]edge5562
			var firstWant map[uint64][]byte
			var firstNext uint64
			for _, path := range paths {
				es := read5562(path)
				m := map[edge5562]uint64{}
				rows := map[uint64]edge5562{}
				for _, v := range es {
					i, ok := old[v]
					if !ok {
						i = next
						next++
					}
					m[v] = i
					rows[i] = v
				}
				if len(rows) != len(m) {
					t.Fatal("stable ID collision")
				}
				now := map[uint64][]byte{}
				for i, v := range rows {
					g := i / uint64(n)
					if _, ok := now[g]; ok {
						continue
					}
					if n == 1 {
						now[g] = val5562(v)
					} else {
						now[g] = fixed5562(rows, g*uint64(n), n)
					}
				}
				b := &RecordBatch{Expect: r.Gen}
				for g, v := range now {
					if !bytes.Equal(prev[g], v) {
						b.Ops = append(b.Ops, RecordOp{Op: "put", Key: gphPlaceKey(g), Value: v})
					}
				}
				for g := range prev {
					if _, ok := now[g]; !ok {
						b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: gphPlaceKey(g)})
					}
				}
				slices.SortFunc(b.Ops, func(a, b RecordOp) int { return strings.Compare(a.Key, b.Key) })
				if len(b.Ops) == 0 || len(b.Ops) > recBatchOps {
					t.Fatal("batch", len(b.Ops))
				}
				start := time.Now()
				res, e := s.RecordsCommit(r.ID, b)
				elapsed := time.Since(start)
				if e != nil || !res.Committed {
					t.Fatal("publish", e)
				}
				r = res.Root
				if int(r.Records) != len(now) {
					t.Fatal("root records")
				}
				rd, e := s.RecordsOpen(r.ID, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				verify5562(t, rd, rows, n, next, now)
				random := make([]uint64, 1024)
				for i := range random {
					random[i] = uint64(rng.Int64N(int64(next)))
				}
				cluster := make([]uint64, 1024)
				for i := 0; i < 16; i++ {
					base := uint64(rng.Int64N(int64(next)))
					for j := 0; j < 64; j++ {
						cluster[64*i+j] = min(base+uint64(j), next-1)
					}
				}
				for mode, queries := range [][]uint64{random, cluster} {
					c := nativePlace5562{seen: map[[32]byte]bool{}, pages: map[[32]byte]*ftNode{}}
					var vals int64
					start := time.Now()
					for _, i := range queries {
						g := i / uint64(n)
						raw, ok, e := rd.Get(gphPlaceKey(g))
						if e != nil || ok != (now[g] != nil) {
							t.Fatal("native get", e)
						}
						if ok {
							var v edge5562
							var present bool
							if n == 1 {
								v, present = getEdge5562(raw)
							} else {
								v, present = fixedFind5562(raw, n, int(i%uint64(n)))
							}
							want, have := rows[i]
							if present != have || have && v != want {
								t.Fatal("point identity")
							}
							vals += int64(len(raw))
						} else if _, have := rows[i]; have {
							t.Fatal("missing group")
						}
					}
					point := time.Since(start)
					for _, i := range queries {
						_, e := c.charge(rd, gphPlaceKey(i/uint64(n)))
						if e != nil {
							t.Fatal(e)
						}
					}
					t.Logf("point width%d window%s mode%d totalPathB%d uniquePathB%d valueB%d warmNs%d", n, filepath.Base(path), mode, c.total, c.unique, vals, point.Nanoseconds())
				}
				rd.Close()
				t.Logf("publish width%d window%s active%d high%d records%d values%d puts%d deletes%d nodeNew%d nodeB%d chunkNew%d chunkB%d publishNs%d", n, filepath.Base(path), len(rows), next, r.Records, r.ValueBytes, res.Put, res.Deleted, res.NodesNew, res.NodeBytes, res.ChunksNew, res.ChunkBytes, elapsed.Nanoseconds())
				if firstGen == 0 {
					firstGen = r.Gen
					firstRows = rows
					firstWant = now
					firstNext = next
				}
				old, prev = m, now
			}
			var fileBytes int64
			var files int
			if e = filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.Type().IsRegular() {
					x, e := d.Info()
					if e != nil {
						return e
					}
					fileBytes += x.Size()
					files++
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			s.Close()
			s = nil
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			rd, e := s.RecordsOpen(r.ID, firstGen)
			if e != nil {
				t.Fatal(e)
			}
			verify5562(t, rd, firstRows, n, firstNext, firstWant)
			rd.Close()
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep native", e, v)
			}
			t.Logf("historical reopen/deep exact width%d files%d logicalFileBytes%d", n, files, fileBytes)
		})
	}
}
