//go:build f15bench

package main

// F15 prime harness (not a regression test). Codes every record of a panel family with the engine's own
// LZRC block coder (64 KiB restartable blocks, the cold-record geometry) primed by different contexts, and
// decodes every coded block with the engine's decoder to prove exact reconstruction. Contexts:
//   none            no dictionary (unprimed blocks)
//   pack            the engine's pack dictionary (stageNativeDict sampling: 4 x 128 B from <= 64 records)
//   cover:B:k:d     a family dictionary of B bytes chosen by COVER segment selection (Liao et al. 2016,
//                   zstd's cover.c design, reimplemented here) over the family's records
//   file:PATH       dictionary content read from a file (external control, e.g. zstd-trained content)
//   solid           the whole family as one LZRC stream (weaker contract, reference only)
//   obj             each distinct object as one LZRC stream without restarts (reference only)
//   group:G[:cover] consecutive records joined into solid units of >= G bytes (no restarts inside a unit),
//                   optionally primed by the COVER 32 KiB dictionary; read_amp is the mean bytes decoded per
//                   byte read when one record is read from its unit's start (an access-cost axis)
// Every dictionary is charged as the LZRC stream that decodes to it (codec 7); the model its decode leaves
// is the blocks' starting model, as in the engine. Records are the engine's distinct CDC chunks of each
// object (first copy kept); "obj" codes each distinct whole object, "solid" the distinct chunks in order.
// F15_CORPUS=panel F15_FAMILIES=a,b F15_MODES=none,pack,cover:32768:1024:8 F15_OUT=out.jsonl
//   go test -tags f15bench -run TestF15Prime -count=1 -timeout 0 .

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type f15Obj struct {
	name string
	data []byte
}

func f15Load(t *testing.T, corpus, fam string) (objs []f15Obj, kind string) {
	f, err := os.Open(filepath.Join(corpus, "manifest.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan()
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		if r[0] != fam {
			continue
		}
		kind = r[2]
		d, err := os.ReadFile(filepath.Join(corpus, fam, r[3]))
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(d)) != r[5] {
			t.Fatalf("%s/%s: sha mismatch", fam, r[3])
		}
		objs = append(objs, f15Obj{r[3], d})
	}
	return
}

// f15Records cuts each object into the engine's CDC chunks (16/64/256 KiB), the cold pack's records,
// keeping the first copy of each distinct chunk (the engine stores a chunk once by its SHA-256).
func f15Records(objs []f15Obj) [][]byte {
	var recs [][]byte
	seen := map[[32]byte]bool{}
	for _, o := range objs {
		d := o.data
		for len(d) > 0 {
			n := findCDCBoundary(d, true)
			if h := sha256.Sum256(d[:n]); !seen[h] {
				seen[h] = true
				recs = append(recs, d[:n])
			}
			d = d[n:]
		}
	}
	return recs
}

// f15PackDict reproduces stageNativeDict's sample choice over records in pack order.
func f15PackDict(recs [][]byte) []byte { return trainPackDict(f15PackPick(recs)) }

// f15PackPick is the record sample stageNativeDict trains from: up to 64 compressible records over 4 KiB.
func f15PackPick(recs [][]byte) [][]byte {
	k := min(2*packDictRecords, len(recs))
	var pick [][]byte
	probe := newPackCompressor()
	for i := range k {
		data := recs[i*len(recs)/k]
		if len(data) <= 1<<packBlockMinLog {
			continue
		}
		if _, codec := probe.encodeIndependent(data[:min(len(data), 8<<10)]); codec == packCodecDeflate {
			pick = append(pick, data)
		}
	}
	if len(pick) > packDictRecords {
		thin := make([][]byte, packDictRecords)
		for i := range thin {
			thin[i] = pick[i*len(pick)/packDictRecords]
		}
		pick = thin
	}
	return pick
}

// f15CoverPick is the candidate patch's training sample: n records spread evenly over the pack, any size,
// kept when a DEFLATE probe of their first 8 KiB compresses (as the engine's probe), each contributing at
// most perCap bytes from its middle, at most totCap bytes in all.
func f15CoverPick(recs [][]byte, n, perCap, totCap int) [][]byte {
	k := min(n, len(recs))
	probe := newPackCompressor()
	var pick [][]byte
	tot := 0
	for i := range k {
		data := recs[i*len(recs)/k]
		if _, codec := probe.encodeIndependent(data[:min(len(data), 8<<10)]); codec != packCodecDeflate {
			continue
		}
		if len(data) > perCap {
			o := (len(data) - perCap) / 2
			data = data[o : o+perCap]
		}
		if tot+len(data) > totCap {
			break
		}
		pick = append(pick, data)
		tot += len(data)
	}
	return pick
}

// f15Anchors picks whole records as an in-place library: records ranked by the mean number of records
// sharing each of their 8-byte d-mers (2^22-entry table, a record counts once per d-mer), taken best first
// until B bytes; the library is the anchors in pack order. Anchors are stored as ordinary records, so the
// library costs only references.
func f15Anchors(recs [][]byte, B int) (anchors, others [][]byte, lib []byte) {
	const fbits, d = 22, 8
	hash := func(b []byte) uint32 { return uint32(binary.LittleEndian.Uint64(b) * 0x9E3779B97F4A7C15 >> (64 - fbits)) }
	freq := make([]uint32, 1<<fbits)
	last := make([]int32, 1<<fbits)
	for i := range last {
		last[i] = -1
	}
	for ri, r := range recs {
		for i := 0; i+d <= len(r); i++ {
			if h := hash(r[i:]); last[h] != int32(ri) {
				last[h] = int32(ri)
				freq[h]++
			}
		}
	}
	score := make([]float64, len(recs))
	for ri, r := range recs {
		var s float64
		for i := 0; i+d <= len(r); i++ {
			s += float64(freq[hash(r[i:])] - 1)
		}
		score[ri] = s / float64(max(1, len(r)))
	}
	order := make([]int, len(recs))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(score[b], score[a]) })
	pick := make([]bool, len(recs))
	n := 0
	for _, i := range order {
		if n+len(recs[i]) > B || score[i] <= 0 {
			continue
		}
		pick[i] = true
		n += len(recs[i])
	}
	for i, r := range recs {
		if pick[i] {
			anchors = append(anchors, r)
			lib = append(lib, r...)
		} else {
			others = append(others, r)
		}
	}
	return
}

// coverDict selects B bytes of k-byte segments that cover the d-mers present in the most distinct samples
// (fastCOVER-style counting in a 2^22 table; segment scores count each distinct d-mer once). Segments are
// placed from the end of the dictionary backwards, best first, so the most useful bytes sit closest to
// the data. Deterministic.
func coverDict(samples [][]byte, B, k, d int) []byte {
	const fbits = 22
	hash := func(b []byte) uint32 {
		var v uint64
		for i := range d {
			v = v<<8 | uint64(b[i])
		}
		return uint32((v * 0x9E3779B97F4A7C15) >> (64 - fbits))
	}
	freq := make([]uint32, 1<<fbits)
	last := make([]int32, 1<<fbits)
	for i := range last {
		last[i] = -1
	}
	var buf []byte
	for si, s := range samples {
		for i := 0; i+d <= len(s); i++ {
			h := hash(s[i:])
			if last[h] != int32(si) {
				last[h] = int32(si)
				freq[h]++
			}
		}
		buf = append(buf, s...)
	}
	if len(buf) < k {
		return nil
	}
	dict := make([]byte, B)
	tail := B
	seg := make([]uint16, 1<<fbits)
	segs := max(1, B/k)
	epochs := max(1, segs) // one segment per epoch, epochs spread over the buffer
	epochSize := max(k, len(buf)/epochs)
	for pass := 0; pass < 4 && tail > 0; pass++ {
		for e := 0; e < epochs && tail > 0; e++ {
			lo, hi := e*epochSize, min(len(buf), (e+1)*epochSize)
			if hi-lo < k {
				continue
			}
			var score, best uint64
			bestAt := -1
			for i := lo; i+d <= hi; i++ {
				h := hash(buf[i:])
				if seg[h] == 0 {
					score += uint64(freq[h])
				}
				seg[h]++
				if i-lo >= k-d+1 {
					o := hash(buf[i-(k-d+1):])
					seg[o]--
					if seg[o] == 0 {
						score -= uint64(freq[o])
					}
				}
				if i-lo >= k-d && score > best {
					best, bestAt = score, i-(k-d)
				}
			}
			for i := max(lo, hi-k-d); i+d <= hi; i++ { // clear the window counters
				seg[hash(buf[i:])] = 0
			}
			clear(seg)
			if bestAt < 0 || best == 0 {
				continue
			}
			s := buf[bestAt : bestAt+k]
			for i := 0; i+d <= len(s); i++ {
				freq[hash(s[i:])] = 0
			}
			n := min(len(s), tail)
			copy(dict[tail-n:tail], s[len(s)-n:])
			tail -= n
		}
	}
	return dict[tail:]
}

type f15Prime struct {
	data   []byte
	stream []byte
	model  *lzrcModel
}

func f15MakePrime(t *testing.T, data []byte) *f15Prime {
	if len(data) == 0 {
		return &f15Prime{}
	}
	stream, ok := newLZRCEncoder().encodeBlock(nil, data, len(data)-1)
	if !ok {
		return &f15Prime{} // as stageNativeDict: a dictionary that does not shrink is not stored
	}
	if len(data) <= packDictMaxBytes {
		r, err := decodeNativeDict(stream, uint32(len(data)), sha256.Sum256(data))
		if err != nil {
			t.Fatal(err)
		}
		return &f15Prime{data, stream, r.value.model}
	}
	// Above the format's 32 KiB dictionary limit (a format extension, labelled as such in results): the
	// same codec-7 semantics, decoding the stream from a reset model and keeping the model it leaves.
	m := new(lzrcModel)
	m.reset()
	win := make([]byte, len(data))
	if err := lzrcDecode(win, 0, stream, m); err != nil || !bytes.Equal(win, data) {
		t.Fatal("large dictionary does not decode")
	}
	return &f15Prime{data, stream, m}
}

type f15Res struct {
	payload, table, recStored, raw, blocks, coded, rawRecs int64
	encNS, decNS                                           int64
}

// f15Code codes recs as engine cold records (64 KiB blocks) primed by p, verifying every coded block.
func f15Code(t *testing.T, recs [][]byte, p *f15Prime, blockLog int) f15Res {
	var res f15Res
	var next atomic.Int64
	var mu sync.Mutex
	var wg sync.WaitGroup
	bs := 1 << blockLog
	for w := 0; w < runtime.GOMAXPROCS(0); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e := newLZRCEncoder()
			if p.model != nil || len(p.data) > 0 { // data without a model: a match window, model reset
				e.setDict(p.data, p.model)
			} else {
				e.setDict(nil, nil)
			}
			var loc f15Res
			win := make([]byte, len(p.data)+bs)
			copy(win, p.data)
			for {
				i := int(next.Add(1) - 1)
				if i >= len(recs) {
					break
				}
				r := recs[i]
				n := (len(r) + bs - 1) / bs
				tbl := int64(packBlockHeader + n*packBlockEntry)
				var pay int64
				for b := range n {
					blk := r[b*bs : min(len(r), (b+1)*bs)]
					t0 := time.Now()
					var out []byte
					ok := false
					if lzrcWorthTrying(blk) {
						out, ok = e.encodeBlock(nil, blk, len(blk)-1)
					}
					loc.encNS += int64(time.Since(t0))
					loc.blocks++
					if !ok {
						pay += int64(len(blk))
						continue
					}
					loc.coded++
					pay += int64(len(out))
					m := new(lzrcModel)
					if p.model != nil {
						*m = *p.model
					} else {
						m.reset()
					}
					w := win[:len(p.data)+len(blk)]
					t1 := time.Now()
					if err := lzrcDecode(w, len(p.data), out, m); err != nil || !bytes.Equal(w[len(p.data):], blk) {
						panic(fmt.Sprintf("block %d of record %d does not decode exactly", b, i))
					}
					loc.decNS += int64(time.Since(t1))
				}
				loc.payload += pay
				loc.table += tbl
				loc.raw += int64(len(r))
				if rec := tbl + pay; rec <= int64(len(r)-max(1, len(r)/16)) {
					loc.recStored += rec
				} else {
					loc.recStored += int64(len(r))
					loc.rawRecs++
				}
			}
			mu.Lock()
			res.payload += loc.payload
			res.table += loc.table
			res.recStored += loc.recStored
			res.raw += loc.raw
			res.blocks += loc.blocks
			res.coded += loc.coded
			res.rawRecs += loc.rawRecs
			res.encNS += loc.encNS
			res.decNS += loc.decNS
			mu.Unlock()
		}()
	}
	wg.Wait()
	return res
}

func f15Emit(t *testing.T, row map[string]any) {
	b, _ := json.Marshal(row)
	t.Logf("%s", b)
	if out := os.Getenv("F15_OUT"); out != "" {
		f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			f.Write(append(b, '\n'))
			f.Close()
		}
	}
}

func TestF15Prime(t *testing.T) {
	corpus := os.Getenv("F15_CORPUS")
	if corpus == "" {
		t.Skip("set F15_CORPUS")
	}
	blockLog := 16
	if v := os.Getenv("F15_BLOCKLOG"); v != "" {
		blockLog, _ = strconv.Atoi(v)
	}
	for _, fam := range strings.Split(os.Getenv("F15_FAMILIES"), ",") {
		objs, kind := f15Load(t, corpus, fam)
		recs := f15Records(objs)
		var logical int64
		for _, r := range recs {
			logical += int64(len(r))
		}
		for _, mode := range strings.Split(os.Getenv("F15_MODES"), ",") {
			row := map[string]any{"family": fam, "kind": kind, "objects": len(objs), "records": len(recs), "logical": logical, "mode": mode, "block": 1 << blockLog}
			t0 := time.Now()
			var dict []byte
			f := strings.Split(mode, ":")
			switch f[0] {
			case "none":
			case "pack":
				dict = f15PackDict(recs)
			case "cover", "coverS": // coverS trains on the engine's own record sample
				B, _ := strconv.Atoi(f[1])
				k, _ := strconv.Atoi(f[2])
				d, _ := strconv.Atoi(f[3])
				src := recs
				if f[0] == "coverS" {
					src = f15PackPick(recs)
				}
				dict = coverDict(src, B, k, d)
			case "hybridP": // hybridP:R - coverP:256:64:4096 with its last R bytes 128-byte samples spread over the sample
				R, _ := strconv.Atoi(f[1])
				pick := f15CoverPick(recs, 256, 64<<10, 4<<20)
				cov := coverDict(pick, 32<<10-R, 1024, 8)
				var tail []byte
				for i := 0; len(pick) > 0 && len(tail) < R; i++ {
					r := pick[i*7919%len(pick)]
					if len(r) < 256 {
						continue
					}
					o := (i * 104729) % (len(r) - 128)
					tail = append(tail, r[o:o+128]...)
					if i > 100000 {
						break
					}
				}
				dict = append(cov, tail...)
			case "coverP": // coverP:n:perCapKiB:totCapKiB, 32 KiB, k 1024, d 8
				n, _ := strconv.Atoi(f[1])
				pc, _ := strconv.Atoi(f[2])
				tc, _ := strconv.Atoi(f[3])
				dict = coverDict(f15CoverPick(recs, n, pc<<10, tc<<10), 32<<10, 1024, 8)
			case "file":
				var err error
				if dict, err = os.ReadFile(f[1]); err != nil {
					t.Fatal(err)
				}
			case "anchor": // anchor:B - in-place shared context: whole records chosen as anchors are the library
				B, _ := strconv.Atoi(f[1])
				anchors, others, lib := f15Anchors(recs, B)
				pa := &f15Prime{}
				pw := &f15Prime{data: lib} // window only: the model starts reset (no stored stream to decode)
				ra := f15Code(t, anchors, pa, blockLog)
				ro := f15Code(t, others, pw, blockLog)
				pm := f15MakePrime(t, lib) // model primed as codec 7 would (an upper bound: needs a coder pass)
				rm := f15Code(t, others, pm, blockLog)
				refs := int64(32 * len(anchors))
				row["anchors"], row["anchor_bytes"], row["refs"] = len(anchors), len(lib), refs
				row["anchor_stored"], row["others_stored"], row["others_stored_primed_model"] = ra.recStored, ro.recStored, rm.recStored
				row["total"] = ra.recStored + ro.recStored + refs
				row["total_primed_model"] = ra.recStored + rm.recStored + refs
				row["verified"] = ra.coded + ro.coded + rm.coded
				f15Emit(t, row)
				continue
			case "group": // group:G[:cover] - consecutive records joined into solid units of >= G bytes
				G, _ := strconv.Atoi(f[1])
				var units [][]byte
				var cur []byte
				var amp, lens int64 // bytes decoded to read each record (from its unit's start), summed
				for _, r := range recs {
					cur = append(cur, r...)
					amp += int64(len(cur))
					lens += int64(len(r))
					if len(cur) >= G {
						units, cur = append(units, cur), nil
					}
				}
				if len(cur) > 0 {
					units = append(units, cur)
				}
				if len(f) > 2 && f[2] == "cover" {
					dict = coverDict(recs, 32<<10, 1024, 8)
				}
				p := f15MakePrime(t, dict)
				res := f15Code(t, units, p, 24)
				row["units"], row["read_amp"] = len(units), float64(amp)/float64(lens)
				row["dict_bytes"], row["dict_stored"] = len(p.data), len(p.stream)
				row["payload"], row["table"], row["rec_stored"], row["raw_records"] = res.payload, res.table, res.recStored, res.rawRecs
				row["total"] = res.recStored + int64(len(p.stream))
				row["enc_cpu_s"], row["dec_cpu_s"], row["verified"] = float64(res.encNS)/1e9, float64(res.decNS)/1e9, res.coded
				f15Emit(t, row)
				continue
			case "solid", "obj":
				var units [][]byte
				if f[0] == "solid" {
					units = [][]byte{slices.Concat(recs...)}
				} else {
					seen := map[[32]byte]bool{}
					for _, o := range objs {
						if h := sha256.Sum256(o.data); !seen[h] {
							seen[h] = true
							units = append(units, o.data)
						}
					}
				}
				var tot int64
				for _, u := range units {
					out, ok := newLZRCEncoder().encodeBlock(nil, u, len(u)-1)
					if !ok {
						tot += int64(len(u))
						continue
					}
					m := new(lzrcModel)
					m.reset()
					w := make([]byte, len(u))
					if err := lzrcDecode(w, 0, out, m); err != nil || !bytes.Equal(w, u) {
						t.Fatalf("%s %s: does not decode", fam, mode)
					}
					tot += int64(len(out))
				}
				row["payload"], row["total"], row["wall_s"] = tot, tot, time.Since(t0).Seconds()
				f15Emit(t, row)
				continue
			default:
				t.Fatalf("mode %q", mode)
			}
			build := time.Since(t0).Seconds()
			p := f15MakePrime(t, dict)
			res := f15Code(t, recs, p, blockLog)
			dictStored := int64(len(p.stream))
			if len(dict) > 0 && f[0] != "file" {
				os.WriteFile(filepath.Join(os.TempDir(), fmt.Sprintf("f15dict-%s-%s.bin", fam, strings.ReplaceAll(mode, ":", "_"))), dict, 0o644)
			}
			row["dict_bytes"], row["dict_stored"], row["dict_build_s"] = len(p.data), dictStored, build
			row["payload"], row["table"], row["rec_stored"], row["raw_records"] = res.payload, res.table, res.recStored, res.rawRecs
			row["blocks"], row["coded_blocks"] = res.blocks, res.coded
			row["total"] = res.recStored + dictStored // one stored copy of the dictionary (the engine writes two)
			row["enc_cpu_s"], row["dec_cpu_s"] = float64(res.encNS)/1e9, float64(res.decNS)/1e9
			row["verified"] = res.coded
			f15Emit(t, row)
		}
	}
}
