//go:build linux

package main

// DF18-C: how much of the repository must a PUT search to find its
// duplicate chunks? Authentic release histories are chunked with the native
// CDC chunker in upload order, and every duplicate chunk is attributed to
// the narrowest scope that would have found it: the same object, the
// previous version of the same key (the manifest a client or planner can
// name cheaply), the last W uploads (a recent-history cache), or only the
// global index.

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

type df18Upload struct {
	family, name string
	chunks       [][32]byte
	sizes        []int
}

// df18FineCut is a research FastCDC-style cut with the engine's gear table
// at an 8 KiB target (2 KiB minimum, 64 KiB maximum, normalized masks), a
// granularity that multiplies the chunk population for the same bytes.
func df18FineCut(d []byte) int {
	const lo, target, hi = 2 << 10, 8 << 10, 64 << 10
	const maskS, maskL = 1<<14 - 1, 1<<12 - 1
	if len(d) <= lo {
		return len(d)
	}
	var hash uint64
	for i := lo; i < min(len(d), hi); i++ {
		hash = hash<<1 + gearTable[d[i]]
		mask := uint64(maskS)
		if i >= target {
			mask = maskL
		}
		if hash&mask == 0 {
			return i + 1
		}
	}
	return min(len(d), hi)
}

func df18ChunkFile(t *testing.T, path string, fine bool) ([][32]byte, []int, time.Duration) {
	t.Helper()
	data, err := os.ReadFile(path)
	mustOK(t, err)
	start := time.Now()
	if fine {
		var sums [][32]byte
		var sizes []int
		for rest := data; len(rest) > 0; {
			n := df18FineCut(rest)
			sums = append(sums, sha256.Sum256(rest[:n]))
			sizes = append(sizes, n)
			rest = rest[n:]
		}
		return sums, sizes, time.Since(start)
	}
	c := newCDCChunker(bytes.NewReader(data))
	defer c.release()
	var sums [][32]byte
	var sizes []int
	for {
		v, err := c.nextView()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		sums = append(sums, sha256.Sum256(v))
		sizes = append(sizes, len(v))
	}
	return sums, sizes, time.Since(start)
}

// df18Admission replays uploads in order and reports the duplicate bytes
// each scope finds. Scopes nest (object ⊂ previous version ⊂ ... ⊂ global)
// only for one family; under interleaving the recent windows are by upload,
// not by key, so the previous-version scope may find what a window misses.
func df18Admission(t *testing.T, order string, uploads []df18Upload) {
	t.Helper()
	windows := []int{1, 4, 16, 64}
	global := map[[32]byte]int{} // chunk -> index of the last upload holding it
	prevOf := map[string]map[[32]byte]bool{}
	var total, unique, inObject, prevVersion int64
	inWindow := make([]int64, len(windows))
	var globalOnly int64 // found globally but by no window and no previous version
	for u, up := range uploads {
		seen := map[[32]byte]bool{}
		prev := prevOf[up.family]
		for k, sum := range up.chunks {
			n := int64(up.sizes[k])
			total += n
			switch last, ok := global[sum]; {
			case seen[sum]:
				inObject += n
			case !ok:
				unique += n
			default:
				if prev[sum] {
					prevVersion += n
				}
				found := prev[sum]
				for w, size := range windows {
					if u-last <= size {
						inWindow[w] += n
						found = true
					}
				}
				if !found {
					globalOnly += n
				}
			}
			seen[sum] = true
			global[sum] = u
		}
		prevOf[up.family] = seen
	}
	dup := total - unique
	row := map[string]any{"order": order, "uploads": len(uploads), "logical_bytes": total, "unique_bytes": unique,
		"duplicate_bytes": dup, "in_object": inObject, "previous_version_of_key": prevVersion, "global_only": globalOnly,
		"distinct_chunks": len(global)}
	for w, size := range windows {
		row["recent_"+strconv.Itoa(size)] = inWindow[w]
	}
	df0Log(t, "DF18_ADMISSION", row)
}

func TestDF18Admission(t *testing.T) {
	root := os.Getenv("ZEROS3_DF18_CORPUS")
	if root == "" {
		t.Skip("set ZEROS3_DF18_CORPUS to the fetch.py output directory")
	}
	for _, fine := range []bool{false, true} {
		df18AdmissionCorpus(t, root, map[bool]string{false: "native-cdc", true: "fine-8k"}[fine], fine)
	}
}

func df18AdmissionCorpus(t *testing.T, root, granularity string, fine bool) {
	t.Helper()
	families, err := os.ReadDir(root)
	mustOK(t, err)
	byFamily := map[string][]df18Upload{}
	var names []string
	var chunkNS time.Duration
	var chunks, bytesIn int64
	for _, f := range families {
		files, err := filepath.Glob(filepath.Join(root, f.Name(), "*"))
		mustOK(t, err)
		slices.Sort(files)
		for _, path := range files {
			sums, sizes, took := df18ChunkFile(t, path, fine)
			chunkNS += took
			chunks += int64(len(sums))
			for _, s := range sizes {
				bytesIn += int64(s)
			}
			byFamily[f.Name()] = append(byFamily[f.Name()], df18Upload{family: f.Name(), name: filepath.Base(path), chunks: sums, sizes: sizes})
		}
		names = append(names, f.Name())
	}
	df0Log(t, "DF18_CHUNKING", map[string]any{"granularity": granularity, "chunks": chunks, "bytes": bytesIn, "chunk_and_hash_ns": chunkNS.Nanoseconds(),
		"ns_per_chunk": float64(chunkNS.Nanoseconds()) / float64(chunks), "mean_chunk_bytes": float64(bytesIn) / float64(chunks)})
	for _, name := range names {
		ups := byFamily[name]
		df18Admission(t, granularity+"/"+name+"/forward", ups)
		rev := slices.Clone(ups)
		slices.Reverse(rev)
		df18Admission(t, granularity+"/"+name+"/reverse", rev)
	}
	// Interleaved: a shared repository receiving every family's releases
	// round-robin, so recent windows mix keys.
	var mixed []df18Upload
	for k := 0; ; k++ {
		added := false
		for _, name := range names {
			if ups := byFamily[name]; k < len(ups) {
				mixed = append(mixed, ups[k])
				added = true
			}
		}
		if !added {
			break
		}
	}
	df18Admission(t, granularity+"/interleaved/forward", mixed)
}
