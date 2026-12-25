package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type id975 struct {
	u, e        [16]byte
	group, page int
}

func prefix975(u [16]byte) int64 {
	var x [8]byte
	copy(x[2:], u[:6])
	return int64(binary.BigEndian.Uint64(x[:]))
}
func read975(t *testing.T, tab *nsTable) (out []id975, groups int, payload int) {
	for pg := 0; pg < tab.pages(); pg++ {
		p, e := tab.readPage(pg, nil)
		if e != nil {
			t.Fatal(e)
		}
		page, e := nsParsePage(p)
		if e != nil {
			t.Fatal(e)
		}
		var key, b []byte
		for pos, row := 0, 0; pos < len(page.rows); row++ {
			if row%nsRestartEvery == 0 {
				groups++
			}
			pos, key, b, e = page.row(pos, key)
			if e != nil {
				t.Fatal(e)
			}
			payload += len(b)
			add := func(u, tag string) {
				uuid, ok := nsParseUUID(u)
				if !ok || len(tag) != 32 {
					t.Fatal("fixture noncanonical identity")
				}
				var etag [16]byte
				n, e := hex.Decode(etag[:], []byte(tag))
				if e != nil || n != 16 {
					t.Fatal(e)
				}
				if string(nsAppendUUID(nil, uuid[:])) != u || hex.EncodeToString(etag[:]) != tag {
					t.Fatal("exact native canonical identity")
				}
				out = append(out, id975{uuid, etag, groups - 1, pg})
			}
			if tab.hist {
				vs, e := tab.g.decodeHistory(b)
				if e != nil {
					t.Fatal(e)
				}
				for _, v := range vs {
					add(v.manifestUUID, v.etag)
				}
			} else {
				v, e := tab.g.decodeObject(b)
				if e != nil {
					t.Fatal(e)
				}
				add(v.manifestUUID, v.etag)
			}
		}
	}
	return
}
func cpu975() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func measureNSRestart975(t *testing.T, g *nsGen) {
	obj, hist := g.tables()
	for _, tab := range []*nsTable{obj, hist} {
		rows, groups, payload := read975(t, tab)
		if len(rows) == 0 {
			continue
		}
		base := make([]int64, groups)
		seen := make([]bool, groups)
		uoff, eoff := make([]int, len(rows)), make([]int, len(rows))
		var uwire, ewire []byte
		freq := map[[16]byte]int{}
		for _, r := range rows {
			freq[r.e]++
		}
		dict := map[[16]byte]uint64{}
		var tags [][16]byte
		for _, r := range rows {
			if freq[r.e] > 1 {
				if _, ok := dict[r.e]; !ok {
					dict[r.e] = uint64(len(tags) + 1)
					tags = append(tags, r.e)
				}
			}
		}
		for i, r := range rows {
			if !seen[r.group] {
				seen[r.group] = true
				base[r.group] = prefix975(r.u)
			}
			uoff[i] = len(uwire)
			uwire = binary.AppendVarint(uwire, prefix975(r.u)-base[r.group])
			uwire = append(uwire, r.u[6:]...)
			eoff[i] = len(ewire)
			idx := dict[r.e]
			ewire = binary.AppendUvarint(ewire, idx)
			if idx == 0 {
				ewire = append(ewire, r.e[:]...)
			}
		}
		decode := func(i int) (u, e [16]byte) {
			r := rows[i]
			p := uwire[uoff[i]:]
			d, n := binary.Varint(p)
			if n <= 0 {
				panic("reference UUID")
			}
			var b [8]byte
			binary.BigEndian.PutUint64(b[:], uint64(base[r.group]+d))
			copy(u[:6], b[2:])
			copy(u[6:], p[n:n+10])
			p = ewire[eoff[i]:]
			idx, n := binary.Uvarint(p)
			if n <= 0 || idx > uint64(len(tags)) {
				panic("reference ETag")
			}
			if idx == 0 {
				copy(e[:], p[n:n+16])
			} else {
				e = tags[idx-1]
			}
			return
		}
		for i, r := range rows {
			u, e := decode(i)
			if u != r.u || e != r.e {
				t.Fatal("exact independent random-access identity", i)
			}
		}
		// Per-page dictionary cost (all repeated tags with raw escape) isolates
		// whether avoiding generation-wide lifetime pays on actual page geometry.
		pageFreq := map[int]map[[16]byte]int{}
		for _, r := range rows {
			if pageFreq[r.page] == nil {
				pageFreq[r.page] = map[[16]byte]int{}
			}
			pageFreq[r.page][r.e]++
		}
		pageCost := map[int]int{}
		pageN := map[int]int{}
		pageIDs := map[int]map[[16]byte]uint64{}
		for _, r := range rows {
			p := r.page
			pageN[p]++
			if pageIDs[p] == nil {
				pageIDs[p] = map[[16]byte]uint64{}
			}
			if pageFreq[p][r.e] > 1 {
				if pageIDs[p][r.e] == 0 {
					pageIDs[p][r.e] = uint64(len(pageIDs[p]) + 1)
					pageCost[p] += 16
				}
				pageCost[p] += len(binary.AppendUvarint(nil, pageIDs[p][r.e]))
			} else {
				pageCost[p] += 17
			}
		}
		local := 0
		for p, n := range pageN {
			local += min(n*16, pageCost[p]+len(binary.AppendUvarint(nil, uint64(len(pageIDs[p]))))+1)
		}
		ub := len(uwire) + 6*groups + 1
		eb := len(ewire) + 16*len(tags) + len(binary.AppendUvarint(nil, uint64(len(tags)))) + 1
		raw := len(rows) * 16
		saving := 2*raw - min(raw, ub) - min(raw, eb)
		t.Logf("ns975 hist=%t rows=%d groups=%d pages=%d payload=%d rawfield=%d uuid_restart=%d etag_global=%d etag_local_adaptive=%d global_tags=%d selected_savings=%d harness_offsets=%d", tab.hist, len(rows), groups, tab.pages(), payload, raw, ub, eb, local, len(tags), saving, 8*len(rows))
		for trial := 0; trial < 6; trial++ {
			for j := 0; j < 2; j++ {
				alt := (trial+j)%2 == 1
				runtime.GC()
				cpu, at := cpu975(), time.Now()
				var h [32]byte
				for q := 0; q < 32768; q++ {
					i := (q*7919 + trial*101) % len(rows)
					var u, e [16]byte
					if alt {
						u, e = decode(i)
					} else {
						u, e = rows[i].u, rows[i].e
					}
					var b [32]byte
					copy(b[:16], u[:])
					copy(b[16:], e[:])
					x := sha256.Sum256(b[:])
					for k := range h {
						h[k] ^= x[k]
					}
				}
				t.Logf("ns975lookup hist=%t trial=%d alt=%t cpu_ns=%d wall=%s hash=%x", tab.hist, trial, alt, cpu975()-cpu, time.Since(at), h)
			}
		}
	}
}
