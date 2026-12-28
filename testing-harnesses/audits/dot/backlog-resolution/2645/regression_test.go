package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func root2645(frame []byte) (p journalPutPayloadV2, d [32]byte, ok bool) {
	if len(frame) < journalHeaderSize+4 || frame[6] != recordTypePutObjectRootV2 {
		return
	}
	b := frame[journalHeaderSize : len(frame)-4]
	if !journalIsBinPut(b) {
		return
	}
	var e error
	d, e = decodeJournalBinPut(b, &p)
	if e != nil {
		return p, d, false
	}
	p.ManifestSHA256 = hex.EncodeToString(d[:])
	return p, d, bytes.Equal(encodeJournalBinPutGen(p, d, b[3] == journalBinPut2[3]), b)
}
func reconstruct2645(base, prior []byte, version string, sec int64, nano int) ([]byte, error) {
	p, d, ok := root2645(base)
	if !ok || p.Previous != nil {
		return nil, fmt.Errorf("base")
	}
	old, _, ok := root2645(prior)
	if !ok {
		return nil, fmt.Errorf("prior")
	}
	p.Previous = &journalArchivedVersionPayload{ManifestUUID: old.ManifestUUID, ManifestSHA256: old.ManifestSHA256, Size: old.Size, ETag: old.ETag, ContentType: old.ContentType, VersionID: version, ArchivedAt: time.Unix(sec, int64(nano)).UTC(), Reason: historyReasonOverwritten}
	payload := encodeJournalBinPutGen(p, d, base[journalHeaderSize+3] == journalBinPut2[3])
	if payload == nil {
		return nil, fmt.Errorf("encode")
	}
	return frame2645(base, payload), nil
}
func frame2645(frame, payload []byte) []byte {
	b := append([]byte{}, frame[:journalHeaderSize]...)
	binary.BigEndian.PutUint32(b[16:20], uint32(len(payload)))
	b = append(b, payload...)
	return binary.BigEndian.AppendUint32(b, crc32.Checksum(b, castagnoliTable))
}
func walkFrames2645(raw []byte) ([][]byte, error) {
	var frames [][]byte
	for len(raw) > 0 {
		if len(raw) < journalHeaderSize+4 {
			return nil, io.ErrUnexpectedEOF
		}
		n := journalHeaderSize + int(binary.BigEndian.Uint32(raw[16:20])) + 4
		if n > len(raw) || n < journalHeaderSize+4 {
			return nil, io.ErrUnexpectedEOF
		}
		f := raw[:n]
		if crc32.Checksum(f[:n-4], castagnoliTable) != binary.BigEndian.Uint32(f[n-4:]) {
			return nil, fmt.Errorf("CRC")
		}
		frames = append(frames, f)
		raw = raw[n:]
	}
	return frames, nil
}
func transform2645(frames [][]byte, structural bool) (out []byte, eligible int) {
	last := map[string]int{}
	for i, f := range frames {
		p, d, ok := root2645(f)
		tag := byte(0)
		body := f
		var residual []byte
		if ok && structural {
			key := p.Bucket + "\x00" + p.Key
			if j, found := last[key]; found && p.Previous != nil {
				v := p.Previous
				old, _, _ := root2645(frames[j])
				if old.ManifestUUID == v.ManifestUUID && old.ManifestSHA256 == v.ManifestSHA256 && old.Size == v.Size && old.ETag == v.ETag && old.ContentType == v.ContentType {
					p.Previous = nil
					base := frame2645(f, encodeJournalBinPutGen(p, d, f[journalHeaderSize+3] == journalBinPut2[3]))
					again, e := reconstruct2645(base, frames[j], v.VersionID, v.ArchivedAt.Unix(), v.ArchivedAt.Nanosecond())
					if e == nil && bytes.Equal(again, f) {
						uid, uidOK := indexUUID(v.VersionID)
						if !uidOK {
							last[key] = i
							out = append(out, 0)
							out = append(out, f[:len(f)-4]...)
							continue
						}
						residual = binary.AppendUvarint(nil, uint64(i-j))
						residual = append(residual, uid[:]...)
						residual = binary.AppendVarint(residual, v.ArchivedAt.Unix())
						residual = binary.AppendUvarint(residual, uint64(v.ArchivedAt.Nanosecond()))
						if len(base)+len(residual) < len(f) {
							tag = 1
							body = base
							eligible++
						}
					}
				}
			}
			last[key] = i
		}
		out = append(out, tag)
		out = append(out, body[:len(body)-4]...)
		if tag == 1 {
			out = append(out, residual...)
		}
	}
	return
}
func invert2645(data []byte) ([]byte, error) {
	r := bytes.NewReader(data)
	var frames [][]byte
	var raw []byte
	for r.Len() > 0 {
		tag, e := r.ReadByte()
		if e != nil {
			return nil, e
		}
		h := make([]byte, journalHeaderSize)
		if _, e = io.ReadFull(r, h); e != nil {
			return nil, e
		}
		n := int(binary.BigEndian.Uint32(h[16:20]))
		if n < 0 || n > r.Len() || n > maxJournalPayload {
			return nil, fmt.Errorf("frame length")
		}
		payload := make([]byte, n)
		if _, e = io.ReadFull(r, payload); e != nil {
			return nil, e
		}
		b := frame2645(h, payload)
		if tag == 1 {
			j, e := binary.ReadUvarint(r)
			if e != nil || j == 0 || j > uint64(len(frames)) {
				return nil, fmt.Errorf("ordinal")
			}
			var uid [16]byte
			if _, e = io.ReadFull(r, uid[:]); e != nil {
				return nil, e
			}
			v := nsAppendUUID(nil, uid[:])
			sec, e := binary.ReadVarint(r)
			if e != nil {
				return nil, e
			}
			nano, e := binary.ReadUvarint(r)
			if e != nil || nano >= 1e9 {
				return nil, fmt.Errorf("time")
			}
			b, e = reconstruct2645(b, frames[uint64(len(frames))-j], string(v), sec, int(nano))
			if e != nil {
				return nil, e
			}
		} else if tag != 0 {
			return nil, fmt.Errorf("tag")
		}
		frames = append(frames, b)
		raw = append(raw, b...)
	}
	return raw, nil
}
func deflate2645(b []byte) ([]byte, error) {
	var out bytes.Buffer
	w, e := flate.NewWriter(&out, sealFlateLevel)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(b); e != nil {
		return nil, e
	}
	e = w.Close()
	return out.Bytes(), e
}
func inflate2645(b []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(b))
	defer r.Close()
	return io.ReadAll(r)
}
func TestBacklogJournalPrevious2645(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	rootA := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go"
	rootB := "/workspace/scratch/59970b1bf780/zs-go128rc1/go"
	va, e := os.ReadFile(filepath.Join(rootA, "VERSION"))
	must(e)
	vb, e := os.ReadFile(filepath.Join(rootB, "VERSION"))
	must(e)
	t.Logf("actual source releases %s / %s", bytes.TrimSpace(va), bytes.TrimSpace(vb))
	type pair struct {
		path    string
		a, b    []byte
		changed bool
	}
	var changed, unchanged []pair
	must(filepath.WalkDir(filepath.Join(rootA, "src"), func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(changed) >= 1024 && len(unchanged) >= 512 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		rel, e := filepath.Rel(rootA, p)
		if e != nil {
			return e
		}
		a, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		b, e := os.ReadFile(filepath.Join(rootB, rel))
		if os.IsNotExist(e) {
			return nil
		}
		if e != nil {
			return e
		}
		if len(a) == 0 || len(b) == 0 || len(a) > 65536 || len(b) > 65536 {
			return nil
		}
		if bytes.Equal(a, b) {
			if len(unchanged) < 512 {
				unchanged = append(unchanged, pair{rel, a, b, false})
			}
		} else if len(changed) < 1024 {
			changed = append(changed, pair{rel, a, b, true})
		}
		return nil
	}))
	if len(changed) < 128 || len(unchanged) < 128 {
		t.Fatal("independent corpus too small", len(changed), len(unchanged))
	}
	pairs := append(changed, unchanged...)
	t.Logf("actual same-path changed=%d unchanged=%d", len(changed), len(unchanged))
	for _, mode := range []string{"release-order", "local-order"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			must(s.CreateBucket("fixture"))
			put := func(p pair, new bool) {
				v := p.a
				if new {
					v = p.b
				}
				_, e := s.PutObject("fixture", p.path, v, "text/x-go", nil)
				must(e)
			}
			if mode == "release-order" {
				for _, p := range pairs {
					put(p, false)
				}
				for _, p := range changed {
					put(p, true)
				}
			} else {
				for _, p := range pairs {
					put(p, false)
					if p.changed {
						put(p, true)
					}
				}
			}
			end, last := s.journalEnd()
			raw := make([]byte, end)
			_, e = s.journal.log.ReadAt(raw, 0)
			must(e)
			frames, e := walkFrames2645(raw)
			must(e)
			var blocks [][]byte
			var size int
			for _, f := range frames {
				if size > 0 && size+len(f) > sealBlockTarget {
					size = 0
				}
				if size == 0 {
					blocks = append(blocks, nil)
				}
				blocks[len(blocks)-1] = append(blocks[len(blocks)-1], f...)
				size += len(f)
			}
			for rep := 0; rep < 3; rep++ {
				var sizes [3]int
				var encode, decode [3]time.Duration
				var encAlloc, decAlloc [3]uint64
				var count, selected int
				var best int
				for _, block := range blocks {
					fs, e := walkFrames2645(block)
					must(e)
					var blockSizes [3]int
					for order := 0; order < 3; order++ {
						arm := (order + rep) % 3
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						data := block
						if arm > 0 {
							var n int
							data, n = transform2645(fs, arm == 2)
							if arm == 2 {
								count += n
							}
						}
						compressed, e := deflate2645(data)
						must(e)
						encode[arm] += time.Since(at)
						runtime.ReadMemStats(&b)
						encAlloc[arm] += b.TotalAlloc - a.TotalAlloc
						blockSizes[arm] = len(compressed)
						sizes[arm] += len(compressed)
						runtime.ReadMemStats(&a)
						at = time.Now()
						decoded, e := inflate2645(compressed)
						must(e)
						if arm > 0 {
							decoded, e = invert2645(decoded)
							must(e)
						}
						decode[arm] += time.Since(at)
						runtime.ReadMemStats(&b)
						decAlloc[arm] += b.TotalAlloc - a.TotalAlloc
						if !bytes.Equal(decoded, block) {
							t.Fatal("exact original frame bytes")
						}
					}
					best += min(blockSizes[0], blockSizes[1], blockSizes[2])
					if blockSizes[2] < min(blockSizes[0], blockSizes[1]) {
						selected++
					}
				}
				t.Logf("mode=%s rep=%d actual frames=%d seq=%d logical=%d blocks=%d structural=%d best=%d structural-selected=%d stored=%v encode=%v decode=%v encoding alloc=%v decoding alloc=%v", mode, rep, len(frames), last, len(raw), len(blocks), count, best, selected, sizes, encode, decode, encAlloc, decAlloc)
			}
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			defer s.Close()
			for _, p := range pairs {
				_, got, e := s.GetObject("fixture", p.path)
				must(e)
				if !bytes.Equal(got, p.b) {
					t.Fatal("native final source", p.path)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
