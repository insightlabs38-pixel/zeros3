package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const (
	lr7Ingest = 54
	lr7Ticks  = lr7Ingest + 28
	lr7Block  = 32 << 10
	lr7Body   = 12 * lr7Block
)

var lr7TTL = [...]int{2, 5, 12, 25}

type lr7Record struct {
	hash    [32]byte
	logical int
	payload []byte
	codec   byte
}

func (r *lr7Record) size() int64 { return int64(len(r.payload) + packRecordBytes) }

type lr7Life struct {
	record               *lr7Record
	birth, knownTTL, end int // end used by oracle and independent exact liveness assertions
}

type lr7Root struct {
	start, expiry int
	ref           []int
	bodySHA       [32]byte
}

type lr7Trace struct {
	life     []lr7Life
	born     [lr7Ticks][]int
	roots    [lr7Ticks][]lr7Root
	snapshot [lr7Ticks][]lr7Root
	recordN  int
	graphSHA [32]byte
}

func lr7BodyFor(data []byte, profile, tick, stream, object int) []byte {
	out := make([]byte, lr7Body)
	// A shifting choice of mutable blocks overlays unchanged authentic regions.
	// The shock reverses stability midway through the run, not declared retention.
	rate := []int{7, 5, 3, 2}[stream]
	if profile == 1 && tick >= lr7Ingest/2 {
		rate = 9 - rate
	}
	anchor := object*3457 + stream*21599
	if object%3 == 0 {
		anchor = 0 // explicitly try cross-stream sharing
	}
	for slot := range lr7Body / lr7Block {
		key := anchor + slot*lr7Block
		mark := (slot+object*2+stream)%8 < rate
		if mark {
			period := max(1, 8-rate)
			key += (1 + (tick+object)%100/period) * (12863 + slot*983)
		}
		part := out[slot*lr7Block : (slot+1)*lr7Block]
		for len(part) > 0 {
			base := key % len(data)
			n := copy(part, data[base:])
			part = part[n:]
			key += n
		}
	}
	return out
}

func lr7Build(t *testing.T, data []byte, profile int) *lr7Trace {
	t.Helper()
	tr := new(lr7Trace)
	dict := make(map[[32]byte]*lr7Record)
	liveID := make(map[[32]byte]int)
	comp := newPackCompressor()
	rng := rand.New(rand.NewPCG(59061, uint64(80003+profile)))
	graph := sha256.New()
	for tick := range lr7Ingest {
		for _, order := range rng.Perm(12) {
			stream, object := order/3, order%3
			ttl := lr7TTL[stream]
			body := lr7BodyFor(data, profile, tick, stream, object)
			root := lr7Root{start: tick, expiry: tick + ttl, bodySHA: sha256.Sum256(body)}
			c := newCDCChunker(bytes.NewReader(body))
			for {
				raw, err := c.nextView()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				h := sha256.Sum256(raw)
				rec := dict[h]
				if rec == nil {
					enc, code := comp.encode(raw)
					rec = &lr7Record{hash: h, logical: len(raw), payload: bytes.Clone(enc), codec: code}
					plain, err := decodePackPayloadD(code, rec.payload, uint32(rec.logical), h, nil, nil, true)
					if err != nil || !bytes.Equal(plain, raw) {
						t.Fatalf("codec roundtrip %x: %v", h[:6], err)
					}
					dict[h] = rec
				}
				id, present := liveID[h]
				if !present || tr.life[id].end <= tick {
					id = len(tr.life)
					liveID[h] = id
					tr.life = append(tr.life, lr7Life{record: rec, birth: tick, knownTTL: ttl, end: root.expiry})
					tr.born[tick] = append(tr.born[tick], id)
				}
				life := &tr.life[id]
				life.end = max(life.end, root.expiry)
				if life.birth == tick {
					life.knownTTL = max(life.knownTTL, ttl)
				}
				root.ref = append(root.ref, id)
				fmt.Fprintf(graph, "%d:%x;", id, h)
			}
			c.release()
			fmt.Fprintf(graph, "%d/%d/%x\n", root.start, root.expiry, root.bodySHA)
			tr.roots[tick] = append(tr.roots[tick], root)
			for i := tick; i < root.expiry; i++ {
				tr.snapshot[i] = append(tr.snapshot[i], root)
			}
		}
	}
	copy(tr.graphSHA[:], graph.Sum(nil))
	tr.recordN = len(dict)
	return tr
}

type lr7Pack struct {
	ids  []int
	wire int64
}

const lr7Over = int64(packHeaderSize + packFooterSize)

func lr7Charge(wire int64) int64 { return (wire + 4095) &^ 4095 }

func lr7Place(tr *lr7Trace, moves []int, target int64, mode string, score func(int) int) []lr7Pack {
	if len(moves) == 0 {
		return nil
	}
	var parts [4][]int
	if mode == "oracle" || mode == "policy-sort" {
		moves = slices.Clone(moves)
		slices.SortStableFunc(moves, func(a, b int) int { return score(a) - score(b) })
		parts[0] = moves
	} else if mode == "arrival" {
		parts[0] = moves
	} else {
		classes := make([]int, len(moves))
		for i, id := range moves {
			classes[i] = score(id)
		}
		if mode == "shuffled" {
			r := rand.New(rand.NewPCG(37991, uint64(moves[0]+1)))
			r.Shuffle(len(classes), func(i, j int) { classes[i], classes[j] = classes[j], classes[i] })
		}
		for i, id := range moves {
			life := classes[i]
			k := 0
			for _, threshold := range []int{3, 8, 16} {
				if life > threshold {
					k++
				}
			}
			parts[k] = append(parts[k], id)
		}
	}
	var out []lr7Pack
	for _, part := range parts {
		p := lr7Pack{wire: lr7Over}
		for _, id := range part {
			size := tr.life[id].record.size()
			if len(p.ids) > 0 && p.wire+size > target {
				out = append(out, p)
				p = lr7Pack{wire: lr7Over}
			}
			p.ids, p.wire = append(p.ids, id), p.wire+size
		}
		if len(p.ids) > 0 {
			out = append(out, p)
		}
	}
	return out
}

func lr7VerifyPack(t *testing.T, tr *lr7Trace, p lr7Pack) {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "pack-*.tmp")
	if err != nil {
		t.Fatal(err)
	}
	b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
	defer b.Abort()
	var hdr [packHeaderSize]byte
	putPackHeader(hdr[:])
	b.w.Write(hdr[:])
	for _, id := range p.ids {
		r := tr.life[id].record
		b.addEncoded(r.hash, r.logical, r.payload, r.codec)
	}
	for i, id := range p.ids {
		got, err := b.readRecord(i)
		if err != nil || sha256.Sum256(got) != tr.life[id].record.hash {
			t.Fatalf("pack record %d failed: %v", id, err)
		}
	}
	name, entries, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	if _, got, err := verifyPackFile(name); err != nil || !slices.Equal(got, entries) {
		t.Fatalf("reopened native pack failed: %v", err)
	}
	st, err := os.Stat(name)
	if err != nil || st.Size() != p.wire {
		t.Fatalf("wire prediction %d vs %v (%v)", p.wire, st, err)
	}
}

type lr7Stats struct {
	newWire, copyWire, victimRead, byteEpoch, liveEpoch, peak, overhang int64
	packEpoch, newFanout, newRoots, carries, retire, verify             int64
	newLogical, copiedLogical, victimLogical                            int64
}

func lr7Sim(t *testing.T, tr *lr7Trace, mode string, target int64, deadPct int, packCheck bool) lr7Stats {
	t.Helper()
	var pack []lr7Pack
	var charged int64
	var observed [4][]int
	knownEnd := make([]int, len(tr.life))
	var s lr7Stats
	for tick := range lr7Ticks {
		// Completed examples at this checkpoint only. The candidate cannot see
		// active-but-censored lifetime or expiration from any future root.
		for id, expiry := range knownEnd {
			if expiry == 0 || expiry != tick {
				continue
			}
			r := tr.life[id]
			k := slices.Index(lr7TTL[:], r.knownTTL)
			observed[k] = append(observed[k], tick-r.birth)
			if len(observed[k]) > 64 {
				observed[k] = observed[k][1:]
			}
		}
		for _, root := range tr.roots[tick] {
			for _, id := range root.ref {
				knownEnd[id] = max(knownEnd[id], root.expiry)
			}
		}
		var med [4]int
		for i := range med {
			med[i] = lr7TTL[i]
			if len(observed[i]) > 0 {
				v := slices.Clone(observed[i])
				slices.Sort(v)
				med[i] = v[(len(v)-1)/2]
			}
		}
		score := func(id int) int {
			l := tr.life[id]
			if mode == "oracle" {
				return l.end
			}
			if mode == "oracle-band" {
				return l.end - tick
			}
			x := knownEnd[id] - tick
			if mode == "learned" {
				x = max(x, l.birth+med[slices.Index(lr7TTL[:], l.knownTTL)]-tick)
			}
			return x
		}
		add := func(moves []int, orig bool) {
			for _, p := range lr7Place(tr, moves, target, mode, score) {
				pack = append(pack, p)
				charged += lr7Charge(p.wire)
				var logical int64
				for _, id := range p.ids {
					logical += int64(tr.life[id].record.logical)
				}
				if orig {
					s.newLogical += logical
					s.newWire += p.wire
				} else {
					s.copiedLogical += logical
					s.copyWire += p.wire
					s.carries += int64(len(p.ids))
				}
			}
			s.peak = max(s.peak, charged)
		}
		add(tr.born[tick], true)
		keep := make([]lr7Pack, 0, len(pack))
		var move []int
		var retired int64
		for _, p := range pack {
			var dead int64
			for _, id := range p.ids {
				if knownEnd[id] <= tick {
					dead += tr.life[id].record.size()
				}
			}
			if dead > 0 && (dead == p.wire-lr7Over || (deadPct <= 100 && dead*100 >= int64(deadPct)*(p.wire-lr7Over))) {
				if dead != p.wire-lr7Over {
					s.victimRead += p.wire
					for _, id := range p.ids {
						s.victimLogical += int64(tr.life[id].record.logical)
						if knownEnd[id] > tick {
							move = append(move, id)
						}
					}
				}
				retired += lr7Charge(p.wire)
				s.retire++
			} else {
				keep = append(keep, p)
			}
		}
		pack = keep
		add(move, false)
		charged -= retired
		s.byteEpoch += charged
		s.packEpoch += int64(len(pack))
		mapping := make(map[int]int)
		for j, p := range pack {
			for _, id := range p.ids {
				if (tr.life[id].end > tick) != (knownEnd[id] > tick) {
					t.Fatal("causal liveness differs from graph", tick, id)
				}
				if tr.life[id].end > tick {
					if _, ok := mapping[id]; ok {
						t.Fatal("duplicate live incarnation", tick, id)
					}
					mapping[id] = j
					s.liveEpoch += tr.life[id].record.size()
				}
			}
		}
		want := make(map[int]bool)
		for _, root := range tr.snapshot[tick] {
			seen := make(map[int]bool)
			for _, id := range root.ref {
				j, ok := mapping[id]
				if !ok {
					t.Fatal("lost live root record", tick, id)
				}
				want[id], seen[j] = true, true
			}
			if root.start == tick {
				s.newFanout += int64(len(seen))
				s.newRoots++
			}
		}
		if len(mapping) != len(want) {
			t.Fatal("unrooted live incarnation", tick, len(mapping), len(want))
		}
		if packCheck && len(pack) > 0 && (tick == 4 || tick == 30 || tick == 56) {
			lr7VerifyPack(t, tr, pack[(tick+len(pack)/2)%len(pack)])
			if len(tr.snapshot[tick]) > 0 {
				root := tr.snapshot[tick][tick%len(tr.snapshot[tick])]
				h := sha256.New()
				for _, id := range root.ref {
					r := tr.life[id].record
					bytes, err := decodePackPayloadD(r.codec, r.payload, uint32(r.logical), r.hash, nil, nil, true)
					if err != nil {
						t.Fatal(err)
					}
					h.Write(bytes)
				}
				if !bytes.Equal(h.Sum(nil), root.bodySHA[:]) {
					t.Fatal("restored root bytes differ from ingress")
				}
			}
			s.verify++
		}
	}
	if charged != 0 || len(pack) != 0 || s.newRoots != 12*lr7Ingest {
		t.Fatal("bad quiet tail or ingress accounting", charged, len(pack), s.newRoots)
	}
	s.overhang = s.byteEpoch - s.liveEpoch
	return s
}

func TestLR7(t *testing.T) {
	fmt.Println("RESULT,corpus,profile,targetKiB,deadPct,mode,records,incarnations,newWire,copyWire,victimRead,byteEpoch,liveEpoch,peak,overhang,packEpoch,fanoutSum,fanoutRoots,carried,retired,nativePackChecks,graphSHA")
	fmt.Println("LOGICAL,corpus,profile,capKiB,deadPct,mode,newLogical,copiedLogical,victimLogical")
	for _, name := range []string{"engine-dev", "compiler-elf", "timezone-crosscheck", "parquet-plain"} {
		data, err := os.ReadFile(filepath.Join("input", name))
		if err != nil || len(data) == 0 {
			t.Fatalf("input %s: %v", name, err)
		}
		for profile := 0; profile < 2; profile++ {
			tr := lr7Build(t, data, profile)
			var liveEpoch int64
			for _, size := range []int{128, 512} {
				for _, limit := range []int{50, 75, 101} {
					for _, mode := range []string{"arrival", "policy", "learned", "oracle"} {
						s := lr7Sim(t, tr, mode, int64(size)<<10, limit, size == 512 && limit == 50)
						if liveEpoch != 0 && liveEpoch != s.liveEpoch {
							t.Fatal("live byte-epochs depend on placement")
						}
						liveEpoch = s.liveEpoch
						fmt.Printf("RESULT,%s,%d,%d,%d,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%x\n", name, profile, size, limit, mode, tr.recordN, len(tr.life), s.newWire, s.copyWire, s.victimRead, s.byteEpoch, s.liveEpoch, s.peak, s.overhang, s.packEpoch, s.newFanout, s.newRoots, s.carries, s.retire, s.verify, tr.graphSHA)
						fmt.Printf("LOGICAL,%s,%d,%d,%d,%s,%d,%d,%d\n", name, profile, size, limit, mode, s.newLogical, s.copiedLogical, s.victimLogical)
					}
				}
			}
		}
	}
}
