package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

type mg483Row struct {
	id   string
	sum  [32]byte
	raw  []byte
	key  string
	want []byte
}
type mg499Entry struct {
	sum [32]byte
	g   uint32
	i   uint16
}
type mg499Group struct {
	off int64
	len int
	raw int
	sum [32]byte
}

func mg499Compress(t *testing.T, rows []mg483Row, cols bool) ([]byte, int) {
	t.Helper()
	raw := binary.AppendUvarint(nil, uint64(len(rows)))
	width := 0
	for _, r := range rows {
		raw = binary.AppendUvarint(raw, uint64(len(r.raw)))
		width = max(width, len(r.raw))
	}
	if cols {
		for j := 0; j < width; j++ {
			for _, r := range rows {
				if j < len(r.raw) {
					raw = append(raw, r.raw[j])
				}
			}
		}
	} else {
		for _, r := range rows {
			raw = append(raw, r.raw...)
		}
	}
	var z bytes.Buffer
	w, e := flate.NewWriter(&z, flate.BestSpeed)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return z.Bytes(), len(raw)
}
func mg499Decode(t *testing.T, z []byte, n int, mode byte) [][]byte {
	t.Helper()
	r := flate.NewReader(bytes.NewReader(z))
	raw, e := io.ReadAll(io.LimitReader(r, int64(n)+1))
	r.Close()
	if e != nil || len(raw) != n {
		t.Fatal("reference valid frame", e)
	}
	b := bytes.NewReader(raw)
	count, e := binary.ReadUvarint(b)
	if e != nil || count == 0 || count > 256 {
		t.Fatal("group count", e)
	}
	var out [][]byte
	width := 0
	var total int
	for range count {
		size, e := binary.ReadUvarint(b)
		if e != nil || size > uint64(n-total) {
			t.Fatal("group length", e)
		}
		total += int(size)
		width = max(width, int(size))
		out = append(out, make([]byte, int(size)))
	}
	if b.Len() != total {
		t.Fatal("exact logical geometry")
	}
	if mode == 0 {
		for _, p := range out {
			if _, e = io.ReadFull(b, p); e != nil {
				t.Fatal(e)
			}
		}
	} else if mode == 1 {
		for j := 0; j < width; j++ {
			for _, p := range out {
				if j < len(p) {
					v, e := b.ReadByte()
					if e != nil {
						t.Fatal(e)
					}
					p[j] = v
				}
			}
		}
	} else {
		t.Fatal("reference layout")
	}
	if b.Len() != 0 {
		t.Fatal("exact complete group")
	}
	return out
}
func mg499Panel(t *testing.T, s *Store, rows []mg483Row, group int, nativeCharge int64) {
	t.Helper()
	dir := t.TempDir()
	f, e := os.Create(filepath.Join(dir, "groups"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var groups []mg499Group
	var entries []mg499Entry
	var off int64
	for at := 0; at < len(rows); at += group {
		rs := rows[at:min(at+group, len(rows))]
		z, n := mg499Compress(t, rs, false)
		z2, n2 := mg499Compress(t, rs, true)
		mode := byte(0)
		if len(z2) < len(z) {
			z, n, mode = z2, n2, 1
		}
		sum := sha256.Sum256(z)
		var hdr [41]byte
		binary.LittleEndian.PutUint32(hdr[:4], uint32(len(z)))
		binary.LittleEndian.PutUint32(hdr[4:8], uint32(n))
		hdr[8] = mode
		copy(hdr[9:], sum[:])
		if _, e = f.Write(hdr[:]); e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(z); e != nil {
			t.Fatal(e)
		}
		groups = append(groups, mg499Group{off, len(z), n, sum})
		for j, r := range rs {
			entries = append(entries, mg499Entry{r.sum, uint32(len(groups) - 1), uint16(j)})
		}
		out := mg499Decode(t, z, n, mode)
		for j, r := range rs {
			if !bytes.Equal(out[j], r.raw) || sha256.Sum256(out[j]) != r.sum {
				t.Fatal("exact original group", j)
			}
		}
		off += int64(len(hdr) + len(z))
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	sort.Slice(entries, func(i, j int) bool { return bytes.Compare(entries[i].sum[:], entries[j].sum[:]) < 0 })
	// Actual serialized index: group count/offsets and complete original 32B
	// digest+uint32 group+uint16 local ordinal. Charge entire index, not just slots.
	var idx []byte
	idx = binary.AppendUvarint(idx, uint64(len(groups)))
	for _, g := range groups {
		idx = binary.LittleEndian.AppendUint64(idx, uint64(g.off))
	}
	idx = binary.AppendUvarint(idx, uint64(len(entries)))
	for _, v := range entries {
		idx = append(idx, v.sum[:]...)
		idx = binary.LittleEndian.AppendUint32(idx, v.g)
		idx = binary.LittleEndian.AppendUint16(idx, v.i)
	}
	isum := sha256.Sum256(idx)
	idx = append(idx, isum[:]...)
	indexPath := filepath.Join(dir, "index")
	if e = os.WriteFile(indexPath, idx, 0600); e != nil {
		t.Fatal(e)
	}
	ib, e := os.ReadFile(indexPath)
	if e != nil || !bytes.Equal(ib, idx) || sha256.Sum256(ib[:len(ib)-32]) != isum {
		t.Fatal("exact stored reference index")
	}
	// Decode actual stored index (not relying on the writer's temporary structs).
	r := bytes.NewReader(ib[:len(ib)-32])
	nc, e := binary.ReadUvarint(r)
	if e != nil || int(nc) != len(groups) {
		t.Fatal("index group count")
	}
	for _, g := range groups {
		var b [8]byte
		if _, e = io.ReadFull(r, b[:]); e != nil || binary.LittleEndian.Uint64(b[:]) != uint64(g.off) {
			t.Fatal("exact group offset")
		}
	}
	nn, e := binary.ReadUvarint(r)
	if e != nil || int(nn) != len(entries) {
		t.Fatal("index rows")
	}
	var decoded []mg499Entry
	for range nn {
		var b [38]byte
		if _, e = io.ReadFull(r, b[:]); e != nil {
			t.Fatal(e)
		}
		decoded = append(decoded, mg499Entry{[32]byte(b[:32]), binary.LittleEndian.Uint32(b[32:36]), binary.LittleEndian.Uint16(b[36:])})
	}
	if r.Len() != 0 {
		t.Fatal("complete index")
	}
	entries = decoded
	var disk int64
	for _, path := range []string{f.Name(), indexPath} {
		st, e := os.Stat(path)
		if e != nil {
			t.Fatal(e)
		}
		disk += st.Sys().(*syscall.Stat_t).Blocks * 512
	}
	t.Logf("group=%d native_record_charge=%d reference_file_bytes=%d reference_allocated=%d index=%d groups=%d", group, nativeCharge, off+int64(len(idx)), disk, len(idx), len(groups))
	for _, pattern := range []string{"sequential", "random"} {
		for rep := 0; rep < 4; rep++ {
			for j := 0; j < 3; j++ {
				mode := (rep + j) % 3
				var h *packHandles
				if mode == 0 {
					h = &packHandles{fds: &s.fds, scratch: true}
				}
				last := -1
				var cache [][]byte
				var bytesRead int64
				var misses int
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				for i := 0; i < 384; i++ {
					k := i % len(rows)
					if pattern == "random" {
						k = i * 7919 % len(rows)
					}
					row := rows[k]
					var data []byte
					if mode == 0 {
						var e error
						data, _, e = s.loadManifestBytesV(row.id, row.sum, h)
						if e != nil {
							t.Fatal(e)
						}
					} else {
						p := sort.Search(len(entries), func(j int) bool { return bytes.Compare(entries[j].sum[:], row.sum[:]) >= 0 })
						if p >= len(entries) || entries[p].sum != row.sum {
							t.Fatal("reference digest lookup")
						}
						en := entries[p]
						g := groups[en.g]
						if mode == 1 || last != int(en.g) {
							var hdr [41]byte
							if _, e = f.ReadAt(hdr[:], g.off); e != nil {
								t.Fatal(e)
							}
							n := int(binary.LittleEndian.Uint32(hdr[:4]))
							rawLen := int(binary.LittleEndian.Uint32(hdr[4:8]))
							z := make([]byte, n)
							if _, e = f.ReadAt(z, g.off+41); e != nil {
								t.Fatal(e)
							}
							if sha256.Sum256(z) != [32]byte(hdr[9:]) {
								t.Fatal("reference frame hash")
							}
							bytesRead += int64(len(z) + 41)
							misses++
							cache = mg499Decode(t, z, rawLen, hdr[8])
							last = int(en.g)
						}
						data = cache[en.i]
					}
					if !bytes.Equal(data, row.raw) || sha256.Sum256(data) != row.sum {
						t.Fatal("exact original record", mode, k)
					}
				}
				elapsed := time.Since(at)
				if h != nil {
					h.close()
				}
				runtime.ReadMemStats(&after)
				t.Logf("group=%d pattern=%s rep=%d mode=%d reads=%d bytes_read_reference=%d misses=%d wall=%s alloc=%d", group, pattern, rep, mode, 384, bytesRead, misses, elapsed, after.TotalAlloc-before.TotalAlloc)
			}
		}
	}
}
func TestBacklogMetaFrame499(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name, path string
		variable   bool
	}{
		{"fixed-ELF", "elf116-corpus/rg-14.1.1.elf", false},
		{"mixed-DEX", "dex111-corpus/calendar-24.dex", true},
	} {
		t.Run(f.name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, f.path))
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("source=%s sha=%x", f.path, sha256.Sum256(raw))
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			var rows []mg483Row
			const n = 768
			for i := range n {
				size := 1024
				ctype := "application/octet-stream"
				var meta map[string]string
				if f.variable {
					size = 512 + (i%13)*512
					ctype = []string{"application/octet-stream", "text/plain", "application/json", "image/png"}[i%4]
					if i%3 == 0 {
						meta = map[string]string{"group": fmt.Sprint(i % 11), "fixture": fmt.Sprintf("row-%04d", i)}
						if i%5 == 0 {
							meta["source-name"] = fmt.Sprintf("release/source-%04d", i)
						}
						if i%7 == 0 {
							meta["content-label"] = "calibrated metadata and source"
						}
					}
				}
				off := i * 7919 % (len(raw) - size)
				want := bytes.Clone(raw[off : off+size])
				key := fmt.Sprintf("r/%05d", i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(want), true, ingestOptions{size: int64(size), overlapFlush: true})
				if e != nil {
					done()
					t.Fatal(e)
				}
				ent, e := s.commitIngested("b", key, ing, ctype, meta, putCondition{})
				done()
				if e != nil {
					t.Fatal(e)
				}
				rows = append(rows, mg483Row{id: ent.manifestUUID, sum: ent.manifestSHA256, key: key, want: want})
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var total, deltaBytes, eligible int
			for i := range rows {
				row := &rows[i]
				m, b, e := s.readManifestSHA(row.id, row.sum)
				if e != nil {
					t.Fatal(e)
				}
				if !bytes.HasPrefix(b, []byte(manifestCompactMagic)) || sha256.Sum256(b) != row.sum {
					t.Fatal("actual native compact root")
				}
				row.raw = bytes.Clone(b)
				total += len(b)
				if u, ok := nsParseUUID(m.ManifestUUID); ok && u[6]>>4 == 7 && u[8]>>6 == 2 {
					if ns, ok := manifestUnixNano(m.CreatedAt); ok {
						ms := int64(binary.BigEndian.Uint64(append([]byte{0, 0}, u[:6]...)))
						// Explicitly restrict reference arithmetic to representable Unix-ns range.
						if ms <= 9223372036854 && ns >= 0 {
							base := ms * 1_000_000
							delta := ns - base
							var scratch [10]byte
							z := binary.PutVarint(scratch[:], delta)
							d, k := binary.Varint(scratch[:z])
							if k != z || base+d != ns {
								t.Fatal("timestamp exact")
							}
							eligible++
							deltaBytes += min(z, 8)
						}
					}
				}
				o447Check(t, s, row.key, row.want)
			}
			o447Deep(t, s)
			wanted := map[[32]byte]bool{}
			for _, r := range rows {
				wanted[r.sum] = true
			}
			got := map[[32]byte]int{}
			var physicalCharge int64
			if e = filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if !d.Type().IsRegular() || !strings.HasSuffix(path, packFileSuffix) {
					return nil
				}
				pi, entries, e := loadPackFile(path)
				if e != nil {
					return e
				}
				for _, en := range entries {
					if wanted[en.sha] {
						got[en.sha]++
						physicalCharge += int64(en.stored) + int64(pi.recHdr()) + int64(packIndexEntrySize)
					}
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			t.Logf("native_packed_manifest_matches=%d/%d actual_record_index_charge=%d", len(got), len(rows), physicalCharge)

			t.Logf("native_manifest_bytes=%d rows=%d uuid_delta_eligible=%d delta_or_raw_bytes=%d raw_timestamp_bytes=%d", total, n, eligible, deltaBytes+8*(n-eligible), 8*n)
			for _, group := range []int{16, 64, 256} {
				mg499Panel(t, s, rows, group, physicalCharge)
			}
		})
	}
}
