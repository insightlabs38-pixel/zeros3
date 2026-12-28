package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type stubPage2627 struct {
	off         int64
	stored, raw int
	sum         [32]byte
}
type packedStub2627 struct {
	f, body   *os.File
	side      remoteSidecar
	id        packIndexIdentity
	pages     []stubPage2627
	pageBytes int
	footer    []byte
	cached    int
	data      []byte
}

func (s *packedStub2627) page(i int) ([]byte, error) {
	if s.cached == i && s.data != nil {
		return s.data, nil
	}
	p := s.pages[i]
	stored := make([]byte, p.stored)
	if _, e := s.f.ReadAt(stored, p.off); e != nil {
		return nil, e
	}
	z := flate.NewReader(bytes.NewReader(stored))
	data, e := io.ReadAll(io.LimitReader(z, int64(p.raw)+1))
	ce := z.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if len(data) != p.raw || sha256.Sum256(data) != p.sum {
		return nil, fmt.Errorf("compact index page proof")
	}
	s.cached, s.data = i, data
	return data, nil
}
func (s *packedStub2627) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fmt.Errorf("negative offset")
	}
	if off >= s.side.Size {
		return 0, io.EOF
	}
	target := len(p)
	p = p[:min(int64(len(p)), s.side.Size-off)]
	n := 0
	for n < len(p) {
		at := off + int64(n)
		if at < s.side.IndexOffset {
			k := int(min(int64(len(p)-n), s.side.IndexOffset-at))
			m, e := s.body.ReadAt(p[n:n+k], at)
			n += m
			if e != nil {
				return n, e
			}
			continue
		}
		pos := at - s.side.IndexOffset
		if pos >= int64(s.id.length) {
			n += copy(p[n:], s.footer[pos-int64(s.id.length):])
			continue
		}
		i := int(pos) / s.pageBytes
		d, e := s.page(i)
		if e != nil {
			return n, e
		}
		j := int(pos) % s.pageBytes
		n += copy(p[n:], d[j:])
	}
	if n < target {
		return n, io.EOF
	}
	return n, nil
}
func allocated2627(path string) (int64, error) {
	fi, e := os.Stat(path)
	if e != nil {
		return 0, e
	}
	return fi.Sys().(*syscall.Stat_t).Blocks * 512, nil
}
func TestBacklogCompactRemoteStubTail2627(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "bin", "go"))
	must(e)
	for _, size := range []int{64, 512, 4096} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(filepath.Join(dir, "store"))
			must(e)
			defer s.Close()
			b, e := s.newPackBuilder(tierCold, nil, 8192)
			must(e)
			seen := map[[32]byte]bool{}
			raw := source
			if size == 4096 {
				raw = elf
			}
			for i := 0; i+size <= len(raw) && len(seen) < 8192; i += size {
				p := raw[i : i+size]
				sha := sha256.Sum256(p)
				if seen[sha] {
					continue
				}
				seen[sha] = true
				b.Add(sha, p)
			}
			path, entries, e := b.Finish()
			must(e)
			info, e := s.publishPack(tierCold, path, entries)
			must(e)
			_, verified, e := verifyPackFile(info.path)
			must(e)
			if len(verified) != len(entries) {
				t.Fatal("complete native pack proof")
			}
			f, e := os.Open(info.path)
			must(e)
			defer f.Close()
			fi, e := f.Stat()
			must(e)
			identity, e := readPackIndexIdentity(f, fi.Size())
			must(e)
			ri, e := buildRemoteReadIndex(f, info.id, entries, 0)
			must(e)
			whole, e := os.ReadFile(info.path)
			must(e)
			side := remoteSidecar{Version: remoteSidecarVersion, ID: info.id, Key: "packs/" + info.id + packFileSuffix, Size: fi.Size(), ObjectSize: fi.Size(), IndexOffset: int64(identity.offset), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(whole)), ReadIndexBytes: int64(len(ri)), ReadIndexSHA256: fmt.Sprintf("%x", sha256.Sum256(ri))}
			must(side.validate())
			native, e := writeRemoteStub(dir, f, side, ri)
			must(e)
			nativeAlloc, e := allocated2627(native)
			must(e)
			stub, e := os.Open(native)
			must(e)
			defer stub.Close()
			wantTail := whole[identity.offset:]
			nativeTail := make([]byte, len(wantTail))
			_, e = stub.ReadAt(nativeTail, int64(identity.offset))
			must(e)
			if !bytes.Equal(nativeTail, wantTail) {
				t.Fatal("native sparse tail")
			}
			readIndex := make([]byte, len(ri))
			_, e = stub.ReadAt(readIndex, packHeaderSize)
			must(e)
			if !bytes.Equal(ri, readIndex) {
				t.Fatal("native read index")
			}
			if len(ri) > 0 {
				_, e = parseRemoteReadIndex(readIndex)
				must(e)
			}
			for _, rows := range []int{256, 1024} {
				pageBytes := rows * packIndexEntrySize
				data := wantTail[:identity.length]
				footer := wantTail[identity.length:]
				var pages []stubPage2627
				var payload bytes.Buffer
				start := time.Now()
				for off := 0; off < len(data); off += pageBytes {
					v := data[off:min(len(data), off+pageBytes)]
					var z bytes.Buffer
					w, e := flate.NewWriter(&z, flate.BestSpeed)
					must(e)
					_, e = w.Write(v)
					must(e)
					must(w.Close())
					pages = append(pages, stubPage2627{int64(payload.Len()), z.Len(), len(v), sha256.Sum256(v)})
					payload.Write(z.Bytes())
				}
				// Actual serialized bounded directory, exact page lengths/digests.
				header := []byte("ZSST-REF")
				header = binary.LittleEndian.AppendUint32(header, uint32(rows))
				header = binary.LittleEndian.AppendUint32(header, uint32(len(pages)))
				for _, p := range pages {
					header = binary.LittleEndian.AppendUint64(header, uint64(p.off))
					header = binary.LittleEndian.AppendUint32(header, uint32(p.stored))
					header = binary.LittleEndian.AppendUint32(header, uint32(p.raw))
					header = append(header, p.sum[:]...)
				}
				headerHash := sha256.Sum256(header)
				header = append(header, headerHash[:]...)
				candidate := filepath.Join(dir, fmt.Sprintf("private-%d.stub", rows))
				cf, e := os.Create(candidate)
				must(e)
				hdr := make([]byte, packHeaderSize)
				_, e = stub.ReadAt(hdr, 0)
				must(e)
				_, e = cf.WriteAt(hdr, 0)
				must(e)
				_, e = cf.WriteAt(ri, packHeaderSize)
				must(e)
				_, e = cf.WriteAt(header, side.IndexOffset)
				must(e)
				_, e = cf.WriteAt(payload.Bytes(), side.IndexOffset+int64(len(header)))
				must(e)
				_, e = cf.WriteAt(footer, side.IndexOffset+int64(len(header)+payload.Len()))
				must(e)
				must(cf.Truncate(side.Size))
				must(cf.Sync())
				must(cf.Close())
				cf, e = os.Open(candidate)
				must(e)
				candidateAlloc, e := allocated2627(candidate)
				must(e)
				persistedHeader := make([]byte, len(header))
				_, e = cf.ReadAt(persistedHeader, side.IndexOffset)
				must(e)
				if !bytes.Equal(persistedHeader, header) || sha256.Sum256(persistedHeader[:len(header)-32]) != headerHash {
					t.Fatal("directory proof")
				}
				// Decode the actual reopened serialized directory, not an in-memory
				// copy of the reference writer's offsets. Bind exact page order.
				if string(persistedHeader[:8]) != "ZSST-REF" || binary.LittleEndian.Uint32(persistedHeader[8:]) != uint32(rows) || binary.LittleEndian.Uint32(persistedHeader[12:]) != uint32(len(pages)) {
					t.Fatal("compact directory shape")
				}
				var reopened []stubPage2627
				var logical, storedEnd int
				for i := 0; i < len(pages); i++ {
					p := persistedHeader[16+i*48 : 16+(i+1)*48]
					off := binary.LittleEndian.Uint64(p)
					stored, rawLen := int(binary.LittleEndian.Uint32(p[8:])), int(binary.LittleEndian.Uint32(p[12:]))
					if off != uint64(storedEnd) || stored <= 0 || rawLen <= 0 || rawLen > pageBytes || storedEnd+stored > payload.Len() {
						t.Fatal("compact page boundaries")
					}
					var sum [32]byte
					copy(sum[:], p[16:])
					reopened = append(reopened, stubPage2627{side.IndexOffset + int64(len(header)) + int64(off), stored, rawLen, sum})
					logical += rawLen
					storedEnd += stored
				}
				if logical != int(identity.length) || storedEnd != payload.Len() {
					t.Fatal("compact directory coverage")
				}
				reopenedFooter := make([]byte, len(footer))
				_, e = cf.ReadAt(reopenedFooter, side.IndexOffset+int64(len(header)+storedEnd))
				must(e)
				if !bytes.Equal(reopenedFooter, footer) {
					t.Fatal("reopened footer")
				}
				v := &packedStub2627{f: cf, body: f, side: side, id: identity, pages: reopened, pageBytes: pageBytes, footer: reopenedFooter, cached: -1}
				reconstructed := make([]byte, len(wantTail))
				_, e = v.ReadAt(reconstructed, side.IndexOffset)
				must(e)
				if !bytes.Equal(reconstructed, wantTail) {
					t.Fatal("exact native canonical index/footer")
				}
				parsed, e := readPackIndexIdentity(v, side.Size)
				must(e)
				if parsed != identity {
					t.Fatal("canonical native index identity")
				}
				es, _, e := readPackLayout(v, side.Size)
				must(e)
				if len(es) != len(verified) {
					t.Fatal("native rows")
				}
				for i := range es {
					if es[i] != verified[i] {
						t.Fatal("native row mismatch", i)
					}
				}
				buildTime := time.Since(start)
				offsets := make([]int64, 2048)
				rng := rand.New(rand.NewSource(2627))
				for i := range offsets {
					offsets[i] = side.IndexOffset + int64(rng.Intn(len(entries))*packIndexEntrySize)
				}
				for _, arm := range []struct {
					name string
					r    io.ReaderAt
				}{{"native", stub}, {"compact", v}} {
					start := time.Now()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					for _, off := range offsets {
						var p [packIndexEntrySize]byte
						_, e = arm.r.ReadAt(p[:], off)
						must(e)
						if !bytes.Equal(p[:], whole[off:off+packIndexEntrySize]) {
							t.Fatal("actual random native row")
						}
					}
					runtime.ReadMemStats(&after)
					t.Logf("actual raw pack size=%d records=%d readIndex=%d rows/page=%d native allocated=%d compact allocated=%d directory=%d payload=%d build/full verify=%s arm=%s random2048 wall=%s allocated=%d", size, len(entries), len(ri), rows, nativeAlloc, candidateAlloc, len(header), payload.Len(), buildTime, arm.name, time.Since(start), after.TotalAlloc-before.TotalAlloc)
				}
				must(cf.Close())
			}
		})
	}
}
