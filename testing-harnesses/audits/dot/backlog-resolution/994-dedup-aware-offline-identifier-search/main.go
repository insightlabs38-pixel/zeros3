package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	cdcMinChunkSize    = 16 * 1024
	cdcTargetChunkSize = 64 * 1024
	cdcMaxChunkSize    = 256 * 1024
	cdcMaskS           = (1 << 16) - 1
	cdcGearSeed        = "ZeroS3/CDCv1/GearTable"
	cdcMaskL           = (1 << 15) - 1
)

var gearTable = buildGearTable()

func buildGearTable() [256]uint64 {
	var t [256]uint64
	for i := 0; i < 256; i++ {
		h := sha256.Sum256([]byte(fmt.Sprintf("%s/%d", cdcGearSeed, i)))
		t[i] = binary.BigEndian.Uint64(h[:8])
	}
	return t
}

// findCDCBoundary returns the length of the chunk that begins at data[0]: the
// first content-defined cut, a forced cut at cdcMaxChunkSize, or all of data
// when no cut is found, which is final only when no bytes follow data;
// streaming callers use cdcCut to resume instead.
func findCDCBoundary(data []byte) int {
	d := data[:min(len(data), cdcMaxChunkSize)]
	if n, _, _ := cdcCut(d, 0, 0); n > 0 {
		return n
	}
	return len(d) // the short final chunk
}

// cdcCut continues the boundary search of a chunk that begins at d[0], where d
// holds its bytes seen so far (at most cdcMaxChunkSize), from offset i with
// rolled state hash; a new chunk starts at i = 0. It returns the cut length
// (content-defined, or cdcMaxChunkSize when d is full), or 0 with the offset
// and state to resume from once more bytes follow; cuts do not depend on how
// the chunk's bytes arrived.
//
// hash = (hash<<1)+gear[b] keeps byte j positions back only in bits >= j, so
// the masked low bits depend on the last cdcMaskLookback bytes alone: nothing
// before min-cdcMaskLookback can change a decision and no cut is possible
// below min, so the roll starts there from zero (high bits differ from a roll
// from the chunk start; no decision reads them).
func cdcCut(d []byte, i int, hash uint64) (int, int, uint64) {
	if len(d) <= i {
		return 0, i, hash
	}
	if i < cdcMinChunkSize-cdcMaskLookback {
		if len(d) < cdcMinChunkSize {
			return 0, i, hash
		}
		i, hash = cdcMinChunkSize-cdcMaskLookback, 0
		for ; i < cdcMinChunkSize-1; i++ {
			hash = hash<<1 + gearTable[d[i]]
		}
	}
	if i < cdcTargetChunkSize-1 {
		end := min(len(d), cdcTargetChunkSize-1)
		j, h := cdcScan(d[i:end], hash, cdcMaskS)
		if j >= 0 {
			return i + j + 1, 0, 0
		}
		i, hash = end, h
	}
	j, h := cdcScan(d[i:], hash, cdcMaskL)
	if j >= 0 {
		return i + j + 1, 0, 0
	}
	if len(d) == cdcMaxChunkSize {
		return len(d), 0, 0
	}
	return 0, len(d), h
}

// cdcScan rolls the gear hash over p and returns the index of the first byte
// after which hash&mask == 0 with that state, or -1 and the final state.
// Each four-byte step derives every state from the carried hash by exact
// modulo-2^64 reassociation (h_k = hash<<(k+1) + t_k, t_k from the step's own
// bytes), so the loop-carried chain is one shift and one add per four bytes
// instead of four dependent shift-adds; indexing from zero below len(p)-3
// proves every load in bounds.
func cdcScan(p []byte, hash, mask uint64) (int, uint64) {
	j := 0
	for ; j < len(p)-3; j += 4 {
		g0, g1, g2, g3 := gearTable[p[j]], gearTable[p[j+1]], gearTable[p[j+2]], gearTable[p[j+3]]
		t1 := g0<<1 + g1
		t2 := t1<<1 + g2
		t3 := t2<<1 + g3
		h0 := hash<<1 + g0
		h1 := hash<<2 + t1
		h2 := hash<<3 + t2
		h3 := hash<<4 + t3
		if h0&mask == 0 {
			return j, h0
		}
		if h1&mask == 0 {
			return j + 1, h1
		}
		if h2&mask == 0 {
			return j + 2, h2
		}
		if h3&mask == 0 {
			return j + 3, h3
		}
		hash = h3
	}
	for ; j < len(p); j++ {
		hash = hash<<1 + gearTable[p[j]]
		if hash&mask == 0 {
			return j, hash
		}
	}
	return -1, hash
}

// cdcMaskLookback is how many trailing bytes can influence the low bits the
// cut masks test; both masks must fit in that many bits.
const cdcMaskLookback = 16

const (
	_ = uint(1<<cdcMaskLookback - 1 - cdcMaskS)
	_ = uint(1<<cdcMaskLookback - 1 - cdcMaskL)
)

// An explicitly limited ASCII identifier tokenizer: maximal [A-Za-z0-9_]+.
// No normalization, stemming, phrase, position or full Unicode support.
func id(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

type terms map[string]struct{}

func tokenize(b []byte, interior bool) terms {
	m := terms{}
	for i := 0; i < len(b); {
		if !id(b[i]) {
			i++
			continue
		}
		j := i + 1
		for j < len(b) && id(b[j]) {
			j++
		}
		if !interior || i > 0 && j < len(b) {
			m[string(b[i:j])] = struct{}{}
		}
		i = j
	}
	return m
}

type indexed struct {
	t    terms
	docs map[int]struct{}
	n    int
}
type docIndex struct {
	path  string
	ord   [][32]byte
	glue  terms
	naive terms
}

func main() {
	root := os.Args[1]
	paths, err := filepath.Glob(filepath.Join(root, "wholetrace47/corpus/*.go.txt"))
	if err != nil || len(paths) != 5 {
		panic("pinned source file count")
	}
	if os.Getenv("ZEROS3_994_COHORT") != "go" {
		if os.Getenv("ZEROS3_994_COHORT") == "cldr" {
			paths = nil
		}
		paths = append(paths, filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	}
	dict := map[[32]byte]*indexed{}
	var docs []docIndex
	var logical, unique, glueBytes, occurrences, naivePost, chunkPost, incidence, gluePost int64
	var nativeTime, naiveTime, indexTime, joinTime time.Duration
	for di, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			panic(e)
		}
		logical += int64(len(b))
		start := time.Now()
		baseline := tokenize(b, false)
		naiveTime += time.Since(start)
		naivePost += int64(len(baseline))
		var offsets []int
		var ord [][32]byte
		for off := 0; off < len(b); {
			start = time.Now()
			n := findCDCBoundary(b[off:])
			chunk := b[off : off+n]
			h := sha256.Sum256(chunk)
			nativeTime += time.Since(start)
			occurrences++
			it, ok := dict[h]
			if !ok {
				start = time.Now()
				it = &indexed{t: tokenize(chunk, true), docs: map[int]struct{}{}, n: n}
				indexTime += time.Since(start)
				dict[h] = it
				unique += int64(n)
				chunkPost += int64(len(it.t))
			} else if it.n != n {
				panic("identity length")
			}
			it.docs[di] = struct{}{}
			ord = append(ord, h)
			offsets = append(offsets, off)
			off += n
		}
		offsets = append(offsets, len(b))
		glue := terms{}
		start = time.Now()
		lastEnd := -1
		for _, off := range offsets {
			if off <= lastEnd {
				continue
			}
			l, r := off, off
			for l > 0 && id(b[l-1]) {
				l--
			}
			for r < len(b) && id(b[r]) {
				r++
			}
			glueBytes += int64(r - l)
			if r > l {
				glue[string(b[l:r])] = struct{}{}
				lastEnd = r
			}
		}
		indexTime += time.Since(start)
		gluePost += int64(len(glue))
		start = time.Now()
		got := terms{}
		for _, h := range ord {
			maps.Copy(got, dict[h].t)
		}
		maps.Copy(got, glue)
		joinTime += time.Since(start)
		if !maps.Equal(got, baseline) {
			for k := range baseline {
				if _, ok := got[k]; !ok {
					panic("missing " + k)
				}
			}
			panic("extra term")
		}
		docs = append(docs, docIndex{filepath.Base(path), ord, glue, baseline})
		fmt.Printf("source=%s bytes=%d sha=%x occurrences=%d terms=%d glue=%d\n", filepath.Base(path), len(b), sha256.Sum256(b), len(ord), len(baseline), len(glue))
	}
	for _, it := range dict {
		incidence += int64(len(it.docs))
	}
	// Exact reverse lookup on every document term, including boundary-only
	// terms, compared with a separately materialized native-naive mapping.
	naive := map[string]uint64{}
	got := map[string]uint64{}
	for i, d := range docs {
		for k := range d.naive {
			naive[k] |= 1 << i
		}
		for k := range d.glue {
			got[k] |= 1 << i
		}
	}
	for _, it := range dict {
		var mask uint64
		for i := range it.docs {
			mask |= 1 << i
		}
		for k := range it.t {
			got[k] |= mask
		}
	}
	if !maps.Equal(naive, got) {
		panic("reverse query result differs")
	}
	var keys []string
	for k := range naive {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	digest := sha256.New()
	for _, k := range keys {
		digest.Write([]byte(k))
		digest.Write([]byte{0})
		digest.Write(binary.LittleEndian.AppendUint64(nil, got[k]))
	}
	// Stress exact glue on artificially tiny boundary cuts, including single token spanning all cuts.
	for _, s := range []string{"_abc123xyz_", "a b c d", "abc def_ghi ", "  abc", "abc", ""} {
		b := []byte(s)
		want := tokenize(b, false)
		m := terms{}
		last := -1
		for at := 0; at <= len(b); at++ {
			if at <= last {
				continue
			}
			l, r := at, at
			for l > 0 && id(b[l-1]) {
				l--
			}
			for r < len(b) && id(b[r]) {
				r++
			}
			if r > l {
				m[string(b[l:r])] = struct{}{}
				last = r
			}
		}
		if !maps.Equal(want, m) {
			panic("boundary control")
		}
	}
	fmt.Printf("summary docs=%d occurrences=%d unique_chunks=%d logical=%d unique=%d glue_scanned=%d naive_doc_postings=%d chunk_term_postings=%d chunk_doc_incidence=%d glue_doc_postings=%d terms=%d native_cdc_hash_ns=%d naive_scan_ns=%d index_token_glue_ns=%d join_ns=%d exact_digest=%x\n", len(docs), occurrences, len(dict), logical, unique, glueBytes, naivePost, chunkPost, incidence, gluePost, len(keys), nativeTime.Nanoseconds(), naiveTime.Nanoseconds(), indexTime.Nanoseconds(), joinTime.Nanoseconds(), digest.Sum(nil))

}
