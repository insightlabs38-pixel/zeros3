//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"runtime"
	"sort"
	"testing"
	"time"
)

type df2ChainPart struct{ off, size int }

type df2ChainVersion struct {
	plan    *deflateTranslatePlan
	wire    []byte
	parents map[[32]byte]df2ChainPart
}

type df2ChainWork struct {
	Bytes                                               int64
	BodyReads, BasisReads, ProgramReads, FramesReplayed int
}

// Parent chunks retain their original digest, offset and length. For the
// terminal request, the preceding representation supplies these bytes and all
// returned chunks are hashed before use. A request cache lives for one GET.
func df2ChainRead(versions []df2ChainVersion, index, start, length int, mode string,
	stored func([32]byte) ([]byte, error)) ([]byte, df2ChainWork, error) {
	var work df2ChainWork
	type key struct {
		version int
		digest  [32]byte
	}
	cache := make(map[key][]byte)
	whole := make(map[int][]byte)
	var frameCache = make(map[[2]int][]byte)
	var read func(int, int, int) ([]byte, error)
	read = func(i, off, n int) ([]byte, error) {
		work.BodyReads++
		node := versions[i]
		fetch := func(id [32]byte) ([]byte, error) {
			ref, basis := node.parents[id]
			if !basis {
				work.ProgramReads++
				return stored(id)
			}
			work.BasisReads++
			k := key{i, id}
			if data, ok := cache[k]; ok {
				return data, nil
			}
			if i == 0 {
				return stored(id)
			}
			var data []byte
			if mode == "eager" {
				parent, ok := whole[i-1]
				if !ok {
					var err error
					parent, err = read(i-1, 0, versions[i-1].plan.index.Size)
					if err != nil {
						return nil, err
					}
					whole[i-1] = parent
				}
				data = parent[ref.off : ref.off+ref.size]
			} else {
				var err error
				data, err = read(i-1, ref.off, ref.size)
				if err != nil {
					return nil, err
				}
			}
			if sha256.Sum256(data) != id {
				return nil, errDeflateTranslate
			}
			cache[k] = data
			return data, nil
		}
		if mode == "frame-cache" {
			return df2CachedChainOutput(node, i, off, n, fetch, frameCache, &work)
		}
		got, bytesRead, err := node.plan.read(off, n, len(node.wire), fetch)
		work.Bytes += bytesRead
		return got, err
	}
	out, err := read(index, start, length)
	return out, work, err
}

// Cache verified DEFLATE frames rather than replaying the same frame once per
// ancestor CDC range. This is request-local and cannot share another GET's work.
func df2CachedChainOutput(node df2ChainVersion, version, start, length int, fetch func([32]byte) ([]byte, error),
	cache map[[2]int][]byte, work *df2ChainWork) ([]byte, error) {
	p := node.plan
	m := &p.index
	if start < 0 || length < 0 || start > m.Size || length > m.Size-start {
		return nil, errDeflateTranslate
	}
	out := make([]byte, length)
	write := func(at int, value []byte) {
		lo, hi := max(at, start), min(at+len(value), start+length)
		for j := lo; j < hi; j++ {
			out[j-start] |= value[j-at]
		}
	}
	write(0, m.Header)
	write(m.HeaderLen+m.DeflateLen, m.Trailer)
	chunks := make(map[int][]byte)
	load := func(off, n int) ([]byte, error) {
		at := p.baseOffset + off
		if off < 0 || n < 1 || at > m.BaseSize-8 || n > m.BaseSize-8-at {
			return nil, errDeflateTranslate
		}
		first, last := sort.SearchInts(m.sourceEnds, at+1), sort.SearchInts(m.sourceEnds, at+n)
		var result []byte
		for k := first; k <= last; k++ {
			b := chunks[k]
			if b == nil {
				got, err := fetch(m.Sources[k])
				if err != nil {
					return nil, err
				}
				if len(got) != m.SourceSizes[k] {
					return nil, errDeflateTranslate
				}
				work.Bytes += int64(len(got))
				chunks[k], b = got, got
			}
			origin := m.sourceEnds[k] - m.SourceSizes[k]
			part := b[max(0, at-origin):min(len(b), at+n-origin)]
			if first == last {
				return part, nil
			}
			result = append(result, part...)
		}
		return result, nil
	}
	first := sort.Search(len(m.Frames), func(i int) bool { return m.HeaderLen+(m.Frames[i].End+7)/8 > start })
	for i := first; i < len(m.Frames); i++ {
		f := m.Frames[i]
		at := m.HeaderLen + f.Start/8
		if at >= start+length {
			break
		}
		key := [2]int{version, i}
		verified := cache[key]
		if verified == nil {
			wire, err := fetch(f.Program)
			if err != nil {
				return nil, err
			}
			verified, err = translateReplayFrame(wire, f, m.SourceTables, load, p.corrected)
			if err != nil || sha256.Sum256(verified) != f.Sum {
				return nil, errDeflateTranslate
			}
			cache[key] = verified
			work.Bytes += int64(len(wire))
			work.FramesReplayed++
		}
		write(at, verified)
	}
	if m.Pad > 0 {
		write(m.HeaderLen+m.DeflateLen-1, []byte{m.Tail << uint(8-m.Pad)})
	}
	if start == 0 && length == m.Size && sha256.Sum256(out) != m.Root {
		return nil, errDeflateTranslate
	}
	return out, nil
}

func df2ChainPanel(t *testing.T, family string, objects []df0Object) {
	t.Helper()
	l := newAuthLab(t)
	var versions []df2ChainVersion
	var recordRows [][]byte
	for _, obj := range objects {
		l.put(obj.key, obj.raw)
	}
	for i := 1; i < len(objects); i++ {
		base, target := objects[i-1], objects[i]
		var parts []repMember
		parents := make(map[[32]byte]df2ChainPart)
		for _, part := range gf1NativeParts(t, base.raw, l.man(base.key)) {
			parts = append(parts, part.member)
			parents[part.member.SHA] = df2ChainPart{part.end - len(part.payload), len(part.payload)}
			if i == 1 {
				recordRows = append(recordRows, part.payload)
			}
		}
		wire, _, _ := gf7Compile(t, base.raw, target.raw, "distance-corrected", parts, func(data []byte) [32]byte {
			id := sha256.Sum256(data)
			recordRows = append(recordRows, data)
			return id
		})
		p, err := parseDeflateTranslate(wire)
		mustOK(t, err)
		versions = append(versions, df2ChainVersion{p, wire, parents})
		// In addition to the catalogue, charge a root and parent digest and
		// schema marker per object. Parent chunk offsets are in the catalogue.
		parent := sha256.Sum256(base.raw)
		sum := sha256.Sum256(target.raw)
		desc := append([]byte{1}, parent[:]...)
		desc = append(desc, sum[:]...)
		desc = binary.AppendUvarint(desc, uint64(len(wire)))
		desc = append(desc, wire...)
		recordRows = append(recordRows, desc)
		df0Log(t, "DF2CHAINPACK", map[string]any{"family": family, "versions": i + 1, "native_pack": df2PackNumbers(t, recordRows)})
	}
	reader := newAuthLab(t)
	builder, err := reader.s.newPackBuilder(tierHot, newCompressor(true), len(recordRows))
	mustOK(t, err)
	defer builder.Abort()
	seen := make(map[[32]byte]bool)
	for _, row := range recordRows {
		gf2AddPackRecord(builder, seen, row)
	}
	path, entries, err := builder.Finish()
	mustOK(t, err)
	_, err = reader.s.publishPack(tierHot, path, entries)
	mustOK(t, err)
	reader.close()
	reader.open()
	store := reader.s.casRead

	last := len(versions) - 1
	target := objects[len(objects)-1].raw
	for _, mode := range []string{"lazy", "eager", "frame-cache"} {
		for _, n := range []int{4096, 64 << 10, len(target)} {
			off := (len(target) - n) / 3
			for sample := range 3 {
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start, cpu := time.Now(), fb13CPU()
				got, work, err := df2ChainRead(versions, last, off, n, mode, store)
				elapsed, cpuDelta := time.Since(start).Nanoseconds(), int64(fb13CPU()-cpu)
				runtime.ReadMemStats(&after)
				mustOK(t, err)
				if !bytes.Equal(got, target[off:off+n]) {
					t.Fatal("composed compressed read differs")
				}
				df0Log(t, "DF2CHAINREAD", map[string]any{"family": family, "mode": mode, "bytes": n, "off": off, "sample": sample, "wall_ns": elapsed, "cpu_ns": cpuDelta,
					"allocated_bytes": after.TotalAlloc - before.TotalAlloc, "allocations": after.Mallocs - before.Mallocs, "work": work})
			}
		}
	}
	broken := func(id [32]byte) ([]byte, error) {
		if _, ok := versions[0].parents[id]; ok {
			return nil, errDeflateTranslate
		}
		return store(id)
	}
	if _, _, err := df2ChainRead(versions, last, 0, len(target), "frame-cache", broken); err == nil {
		t.Fatal("accepted missing ancestor basis")
	}
}

func TestDF2ComposedBasis(t *testing.T) {
	root := os.Getenv("ZEROS3_DF0_INPUT")
	if root == "" {
		t.Skip("requires the pinned DF0 fixture directory")
	}
	df2ChainPanel(t, "curl", df2Inputs(t, "curl", root, "curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz", "curl-8.11.1.tar.gz"))
}
