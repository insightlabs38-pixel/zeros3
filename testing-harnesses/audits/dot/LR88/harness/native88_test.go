package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
	"time"
)

type lr88Need struct {
	id  [32]byte
	loc packLoc
}
type lr88Run struct {
	lo, hi     int
	pack       int32
	start, end int64
}

func packStart88(l packLoc) int64 { return int64(l.off) - packRecordHeaderSize }
func packEnd88(l packLoc) int64   { return int64(l.off) + int64(l.stored) }

func makeRuns88(keys []lr88Need, capBytes, maxGap int64) []lr88Run {
	var out []lr88Run
	for i := 0; i < len(keys); {
		x := keys[i].loc
		j := i + 1
		start, end := packStart88(x), packEnd88(x)
		used := end - start
		for j < len(keys) && j-i < 32 {
			y := keys[j].loc
			if y.pack != x.pack || packStart88(y)-end > maxGap || packEnd88(y)-start > capBytes {
				break
			}
			nextUsed := used + packEnd88(y) - packStart88(y)
			if (packEnd88(y)-start-nextUsed)*8 > nextUsed {
				break
			}
			j++
			end = packEnd88(y)
			used = nextUsed
		}
		out = append(out, lr88Run{i, j, x.pack, start, end})
		i = j
	}
	return out
}

// One-shot research helper: candidates hold known primary sealed locators only.
// Fallback invokes ordinary proof for any failed read, header or payload.
func readRuns88(s *Store, st *packState, keys []lr88Need, runs []lr88Run) (readBytes, readOps, fallbacks int64, out []error) {
	out = make([]error, len(keys))
	var h packHandles
	defer h.close()
	var buf, decoded []byte
	for _, run := range runs {
		f, e := h.open(st, run.pack)
		if e == nil {
			n := int(run.end - run.start)
			if cap(buf) < n {
				buf = make([]byte, n)
			}
			buf = buf[:n]
			readOps++
			readBytes += int64(n)
			_, e = f.ReadAt(buf, run.start)
		}
		for i := run.lo; i < run.hi; i++ {
			x := keys[i]
			loc := x.loc
			err := e
			if err == nil {
				lo, hi := int(packStart88(loc)-run.start), int(packEnd88(loc)-run.start)
				b := buf[lo:hi]
				var want [packRecordHeaderSize]byte
				putPackRecordHeader(want[:], packEntry{sha: x.id, logical: loc.logical, stored: loc.stored, codec: loc.codec})
				if !bytes.Equal(b[:packRecordHeaderSize], want[:]) {
					err = fmt.Errorf("read header")
				}
				if err == nil {
					if loc.codec != packCodecRaw && cap(decoded) < int(loc.logical) {
						decoded = make([]byte, loc.logical)
					}
					_, err = decodePackPayloadD(loc.codec, b[packRecordHeaderSize:], loc.logical, x.id, decoded, st.dictFor(loc.pack), true)
				}
			}
			if err != nil {
				fallbacks++
				err = s.copyAtTierH(x.id, loc.tier, nil, &h)
			}
			out[i] = err
		}
	}
	return
}
func TestLR88Native(t *testing.T) {
	for _, codec := range []string{"raw", "blocked"} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		var groups [][][32]byte
		for p := 0; p < 4; p++ {
			var c *packCompressor
			if codec == "blocked" {
				c = &packCompressor{blockLog: 12}
			}
			b, e := s.newPackBuilder(tierWarm, c, 96)
			mustOK(t, e)
			var ids [][32]byte
			for j := 0; j < 96; j++ {
				w := []int{8192, 16384, 65536}[(j+p)%3]
				v := bytes.Repeat([]byte{byte(j + p)}, w)
				binary.LittleEndian.PutUint32(v, uint32(1+j+p*1000))
				id := sha256.Sum256(v)
				ids = append(ids, id)
				b.Add(id, v)
			}
			path, entries, e := b.Finish()
			mustOK(t, e)
			_, e = s.publishPack(tierWarm, path, entries)
			mustOK(t, e)
			groups = append(groups, ids)
		}
		st := s.packSnap()
		for _, shape := range []string{"dense", "stride3", "two-bursts", "one-in-nine-skipped"} {
			var keys []lr88Need
			for _, p := range groups {
				for i, id := range p {
					if shape == "stride3" && i%3 != 0 || shape == "two-bursts" && !(i < 16 || i >= 48 && i < 64) || shape == "one-in-nine-skipped" && i%9 == 0 {
						continue
					}
					loc, ok := st.lookup(id)
					if !ok {
						t.Fatal("missing pack fixture locator")
					}
					keys = append(keys, lr88Need{id, loc})
				}
			}
			run88(t, s, st, keys, codec, shape)
		}
		mustOK(t, s.Close())
	}
}

func run88(t *testing.T, s *Store, st *packState, keys []lr88Need, codec, shape string) {
	slices.SortFunc(keys, func(a, b lr88Need) int {
		if a.loc.pack < b.loc.pack {
			return -1
		}
		if a.loc.pack > b.loc.pack {
			return 1
		}
		if a.loc.off < b.loc.off {
			return -1
		}
		if a.loc.off > b.loc.off {
			return 1
		}
		return 0
	})
	var demand int64
	for _, k := range keys {
		demand += int64(k.loc.stored) + packRecordHeaderSize
	}
	for j := 0; j < 4; j++ {
		for k := 0; k < 3; k++ {
			mode := (j + k) % 3
			var read, ops, bad int64
			t0 := time.Now()
			switch mode {
			case 0:
				h := &packHandles{}
				for _, q := range keys {
					mustOK(t, s.copyAtTierH(q.id, q.loc.tier, nil, h))
					ops++
				}
				h.close()
				read = demand
			case 1, 2:
				gap := int64(0)
				if mode == 2 {
					gap = 32 << 10
				}
				runs := makeRuns88(keys, 256<<10, gap)
				var es []error
				read, ops, bad, es = readRuns88(s, st, keys, runs)
				for _, e := range es {
					mustOK(t, e)
				}
			}
			if bad != 0 || read < demand || (read-demand)*8 > demand {
				t.Fatal("invalid read receipt", bad, read, demand)
			}
			fmt.Printf("LR88\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", codec, shape, j, mode, len(keys), read, ops, time.Since(t0).Microseconds())
		}
	}
}
