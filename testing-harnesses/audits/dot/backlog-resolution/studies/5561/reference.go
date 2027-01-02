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
)

type edge struct {
	a, b uint64
	typ  uint64
}

func id(b []byte, x uint64) []byte {
	n := (bits.Len64(x) + 7) / 8
	b = append(b, byte(0x20+n))
	for n--; n >= 0; n-- {
		b = append(b, byte(x>>(8*n)))
	}
	return b
}
func take(b []byte) (uint64, []byte, bool) {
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
func val(e edge) []byte { return id(id(id(nil, e.a), e.typ), e.b) }
func getEdge(b []byte) (edge, bool) {
	a, b, ok := take(b)
	if !ok {
		return edge{}, false
	}
	t, b, ok := take(b)
	if !ok {
		return edge{}, false
	}
	c, b, ok := take(b)
	return edge{a, c, t}, ok && len(b) == 0 && t > 0 && t <= 4
}
func read(p string) []edge {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	var out []edge
	m := map[edge]bool{}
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
		k := edge{x, y, uint64(z + 2)}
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
func block(rows map[uint64]edge, base uint64, n int) []byte {
	// Bitmap plus big-endian 16-bit offsets, followed by the exact native place payloads.
	mask := make([]byte, n/8)
	var offs, data []byte
	for j := 0; j < n; j++ {
		if v, ok := rows[base+uint64(j)]; ok {
			mask[j/8] |= 1 << uint(j%8)
			offs = binary.BigEndian.AppendUint16(offs, uint16(len(data)))
			data = append(data, val(v)...)
		}
	}
	if len(offs) == 0 {
		return nil
	}
	offs = binary.BigEndian.AppendUint16(offs, uint16(len(data)))
	return append(append(mask, offs...), data...)
}
func find(raw []byte, n, at int) (edge, bool) {
	if len(raw) == 0 {
		return edge{}, false
	}
	if len(raw) < n/8 || at < 0 || at >= n {
		panic("block bounds")
	}
	mask := raw[:n/8]
	if mask[at/8]&(1<<uint(at%8)) == 0 {
		return edge{}, false
	}
	count, rank := 0, 0
	for i, v := range mask {
		c := bits.OnesCount8(v)
		count += c
		if i < at/8 {
			rank += c
		} else if i == at/8 {
			rank += bits.OnesCount8(v & byte((1<<uint(at%8))-1))
		}
	}
	header := n/8 + 2*(count+1)
	if header > len(raw) {
		panic("offset bounds")
	}
	o := raw[n/8 : header]
	a, b := int(binary.BigEndian.Uint16(o[2*rank:])), int(binary.BigEndian.Uint16(o[2*rank+2:]))
	if a > b || b > len(raw)-header {
		panic("bad offset")
	}
	return getEdge(raw[header+a : header+b])
}

// Fixed widths per block, independently for each endpoint and type. The
// bitmap maps stable IDs to a compact ordinal; each endpoint uses an unsigned
// minimum-relative delta; full native triple is recovered without scanning.
func fixed(rows map[uint64]edge, base uint64, n int) []byte {
	mask := make([]byte, n/8)
	var v []edge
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
	out = id(id(out, minA), minB)
	return append(out, raw...)
}
func fixedFind(raw []byte, n, at int) (edge, bool) {
	if len(raw) == 0 {
		return edge{}, false
	}
	if len(raw) < n/8+2 || at < 0 || at >= n {
		panic("fixed bounds")
	}
	mask := raw[:n/8]
	if mask[at/8]&(1<<uint(at%8)) == 0 {
		return edge{}, false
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
	a, rest, ok := take(raw[n/8+2:])
	if !ok {
		panic("min a")
	}
	b, rest, ok := take(rest)
	if !ok {
		panic("min b")
	}
	stride := wa + wb + 2
	if len(rest) != (count*stride+7)/8 {
		panic("fixed extent")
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
	return edge{a + da, b + db, typ}, true
}

type totals struct{ payload, key, records, changed, lookup, lookupUnique, cluster, clusterUnique int64 }

func main() {
	if len(os.Args) != 2 {
		panic("directory")
	}
	paths, e := filepath.Glob(filepath.Join(os.Args[1], "*.txt"))
	if e != nil || len(paths) != 14 {
		panic("14 windows")
	}
	slices.Sort(paths)
	old := map[edge]uint64{}
	next := uint64(0)
	prev := map[int]map[uint64][32]byte{}
	rng := rand.New(rand.NewPCG(5559, 92))
	for _, p := range paths {
		es := read(p)
		m := map[edge]uint64{}
		rows := map[uint64]edge{}
		var ids []uint64
		for _, v := range es {
			id, ok := old[v]
			if !ok {
				id = next
				next++
			}
			m[v] = id
			rows[id] = v
			ids = append(ids, id)
		}
		slices.Sort(ids)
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
		for _, n := range []int{1, 8, 16, 32, 64, 128, 256} {
			now := map[uint64][32]byte{}
			raws := map[uint64][]byte{}
			var st totals
			for _, i := range ids {
				g := i / uint64(n)
				if _, yes := raws[g]; yes {
					continue
				}
				var raw []byte
				if n == 1 {
					raw = val(rows[i])
				} else {
					raw = fixed(rows, g*uint64(n), n)
				}
				raws[g] = raw
				h := sha256.Sum256(raw)
				now[g] = h
				st.payload += int64(len(raw))
				st.key += int64(1 + len(id(nil, g)))
				st.records++
				if prev[n][g] != h {
					st.changed += int64(len(raw) + 1 + len(id(nil, g)))
				}
			}
			for i := uint64(0); i < next; i++ {
				g := i / uint64(n)
				raw := raws[g]
				want, ok := rows[i]
				var got edge
				var present bool
				if n == 1 {
					got, present = getEdge(raw)
				} else {
					got, present = fixedFind(raw, n, int(i%uint64(n)))
				}
				if present != ok || present && got != want {
					panic(fmt.Sprintf("identity %d %d", n, i))
				}
			}
			measure := func(q []uint64) (int64, int64) {
				var a, b int64
				seen := map[uint64]bool{}
				for _, i := range q {
					g := i / uint64(n)
					raw := raws[g]
					a += int64(len(raw))
					if !seen[g] {
						b += int64(len(raw))
						seen[g] = true
					}
				}
				return a, b
			}
			st.lookup, st.lookupUnique = measure(random)
			st.cluster, st.clusterUnique = measure(cluster)
			retired := 0
			for g := range prev[n] {
				if _, ok := now[g]; !ok {
					retired++
				}
			}
			fmt.Printf("%s n=%d current=%d high=%d records=%d payload=%d keys=%d changed=%d retired_records=%d random=%d random_unique=%d clustered=%d clustered_unique=%d full_exact=yes\n", filepath.Base(p), n, len(rows), next, st.records, st.payload, st.key, st.changed, retired, st.lookup, st.lookupUnique, st.cluster, st.clusterUnique)
			prev[n] = now
		}
		// Strong source-identity check: active ID map cannot silently preserve a reappearing edge's old ID.
		if len(m) != len(rows) {
			panic("id collision")
		}
		old = m
	}
}
