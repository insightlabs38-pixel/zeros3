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
	"testing"
	"time"
)

func root2637(frame []byte) (p journalPutPayloadV2, d [32]byte, ok bool) {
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
func reconstruct2637(base, prior []byte, version string, sec int64, nano int) ([]byte, error) {
	p, d, ok := root2637(base)
	if !ok || p.Previous != nil {
		return nil, fmt.Errorf("base")
	}
	old, _, ok := root2637(prior)
	if !ok {
		return nil, fmt.Errorf("prior")
	}
	p.Previous = &journalArchivedVersionPayload{ManifestUUID: old.ManifestUUID, ManifestSHA256: old.ManifestSHA256, Size: old.Size, ETag: old.ETag, ContentType: old.ContentType, VersionID: version, ArchivedAt: time.Unix(sec, int64(nano)).UTC(), Reason: historyReasonOverwritten}
	payload := encodeJournalBinPutGen(p, d, base[journalHeaderSize+3] == journalBinPut2[3])
	if payload == nil {
		return nil, fmt.Errorf("encode")
	}
	return frame2637(base, payload), nil
}
func frame2637(frame, payload []byte) []byte {
	b := append([]byte{}, frame[:journalHeaderSize]...)
	binary.BigEndian.PutUint32(b[16:20], uint32(len(payload)))
	b = append(b, payload...)
	return binary.BigEndian.AppendUint32(b, crc32.Checksum(b, castagnoliTable))
}
func walkFrames2637(raw []byte) ([][]byte, error) {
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
func transform2637(frames [][]byte) (out []byte, eligible int) {
	last := map[string]int{}
	for i, f := range frames {
		p, d, ok := root2637(f)
		tag := byte(0)
		body := f
		var residual []byte
		if ok {
			key := p.Bucket + "\x00" + p.Key
			if j, found := last[key]; found && p.Previous != nil {
				v := p.Previous
				old, _, _ := root2637(frames[j])
				if old.ManifestUUID == v.ManifestUUID && old.ManifestSHA256 == v.ManifestSHA256 && old.Size == v.Size && old.ETag == v.ETag && old.ContentType == v.ContentType {
					p.Previous = nil
					base := frame2637(f, encodeJournalBinPutGen(p, d, f[journalHeaderSize+3] == journalBinPut2[3]))
					again, e := reconstruct2637(base, frames[j], v.VersionID, v.ArchivedAt.Unix(), v.ArchivedAt.Nanosecond())
					if e == nil && bytes.Equal(again, f) {
						residual = binary.AppendUvarint(nil, uint64(j))
						residual = binary.AppendUvarint(residual, uint64(len(v.VersionID)))
						residual = append(residual, v.VersionID...)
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
		out = binary.AppendUvarint(out, uint64(len(body)))
		out = append(out, body...)
		if tag == 1 {
			out = append(out, residual...)
		}
	}
	return
}
func invert2637(data []byte) ([]byte, error) {
	r := bytes.NewReader(data)
	var frames [][]byte
	var raw []byte
	for r.Len() > 0 {
		tag, e := r.ReadByte()
		if e != nil {
			return nil, e
		}
		n, e := binary.ReadUvarint(r)
		if e != nil || n > uint64(r.Len()) {
			return nil, fmt.Errorf("record length")
		}
		b := make([]byte, int(n))
		if _, e = io.ReadFull(r, b); e != nil {
			return nil, e
		}
		if tag == 1 {
			j, e := binary.ReadUvarint(r)
			if e != nil || j >= uint64(len(frames)) {
				return nil, fmt.Errorf("ordinal")
			}
			l, e := binary.ReadUvarint(r)
			if e != nil || l > uint64(r.Len()) {
				return nil, fmt.Errorf("version length")
			}
			v := make([]byte, int(l))
			if _, e = io.ReadFull(r, v); e != nil {
				return nil, e
			}
			sec, e := binary.ReadVarint(r)
			if e != nil {
				return nil, e
			}
			nano, e := binary.ReadUvarint(r)
			if e != nil || nano >= 1e9 {
				return nil, fmt.Errorf("time")
			}
			b, e = reconstruct2637(b, frames[j], string(v), sec, int(nano))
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
func deflate2637(b []byte) ([]byte, error) {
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
func inflate2637(b []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(b))
	defer r.Close()
	return io.ReadAll(r)
}
func TestBacklogJournalPrevious2637(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var files [][]byte
	must(filepath.WalkDir("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src", func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(files) >= 512 {
			return filepath.SkipAll
		}
		if d.Type().IsRegular() && filepath.Ext(p) == ".go" {
			v, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if len(v) > 0 && len(v) <= 32768 {
				files = append(files, v)
			}
		}
		return nil
	}))
	if len(files) != 512 {
		t.Fatal(len(files))
	}
	for _, mode := range []string{"concentrated", "interleaved", "sparse-overwrite"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			must(s.CreateBucket("fixture"))
			put := func(i, w int) {
				data := append(append([]byte{}, files[i]...), src[(i*31+w*137)%100000:((i*31+w*137)%100000)+32]...)
				_, e := s.PutObject("fixture", fmt.Sprintf("file-%04d", i), data, "", nil)
				must(e)
			}
			switch mode {
			case "concentrated":
				for i := range files {
					for w := 0; w < 4; w++ {
						put(i, w)
					}
				}
			case "interleaved":
				for w := 0; w < 4; w++ {
					for i := range files {
						put(i, w)
					}
				}
			case "sparse-overwrite":
				for i := range files {
					put(i, 0)
				}
				for w := 1; w < 4; w++ {
					for i := 0; i < len(files); i += 16 {
						put(i, w)
					}
				}
			}
			end, last := s.journalEnd()
			raw := make([]byte, end)
			_, e = s.journal.log.ReadAt(raw, 0)
			must(e)
			frames, e := walkFrames2637(raw)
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
			var stock, alt, best, rows, chosen int
			var nativeTime, transformTime, decodeTime time.Duration
			for _, block := range blocks {
				fs, e := walkFrames2637(block)
				must(e)
				at := time.Now()
				a, e := deflate2637(block)
				must(e)
				nativeTime += time.Since(at)
				at = time.Now()
				trans, k := transform2637(fs)
				b, e := deflate2637(trans)
				must(e)
				transformTime += time.Since(at)
				at = time.Now()
				decoded, e := inflate2637(b)
				must(e)
				again, e := invert2637(decoded)
				must(e)
				decodeTime += time.Since(at)
				if !bytes.Equal(again, block) {
					t.Fatal("raw frame difference")
				}
				rows += k
				stock += len(a)
				alt += len(b)
				best += min(len(a), len(b))
				if len(b) < len(a) {
					chosen++
				}
			}
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			defer s.Close()
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual native frames=%d seq=%d bytes=%d blocks=%d exact structural=%d stock=%d transformed=%d best=%d chosen=%d native encode=%s transform encode=%s transformed decode=%s", len(frames), last, len(raw), len(blocks), rows, stock, alt, best, chosen, nativeTime, transformTime, decodeTime)
		})
	}
}
