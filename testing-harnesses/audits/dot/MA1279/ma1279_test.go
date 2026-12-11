package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1279CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}

func ma1279Build(snapshot []byte, id string, objectOffset int64, direct bool, full *[32]byte) ([]byte, error) {
	f := bytes.NewReader(snapshot)
	size := int64(len(snapshot))
	entries, bodySHA, err := readPackLayout(f, size)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	cut := size - packFooterSize
	h.Write(snapshot[:cut])
	var prefix [32]byte
	h.Sum(prefix[:0])
	if prefix != bodySHA || hex.EncodeToString(prefix[:]) != id {
		return nil, fmt.Errorf("remote: pack %s does not hash to its id; nothing was published", id)
	}
	h.Write(snapshot[cut:])
	h.Sum(full[:0])
	rawLog := remoteRawBlockLog
	bs := uint32(1) << rawLog
	align := (-objectOffset) & int64(bs-1) // pack offsets on the object's page grid
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, rawLog, 0, 0, 0, 0, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(align))
	// Readers look a dictionary up in the index only by the digest block headers
	// cite; the second copy is reached through the pack itself (DF33: with larger
	// dictionaries, indexing it too doubled their local cost).
	cited := map[[32]byte]bool{}
	var maxRaw uint32
	for _, e := range entries {
		if e.codec == packCodecRaw && e.logical > bs {
			maxRaw = max(maxRaw, e.logical)
		}
		if isBlockedCodec(e.codec) && e.stored >= packBlockHeader {
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			cited[[32]byte(bh[4:36])] = true
		}
	}
	var data, buf []byte
	if !direct && maxRaw > 0 && maxRaw <= maxPackedChunkBytes {
		buf = make([]byte, 0, int(maxRaw))
	}
	count := 0
	for _, e := range entries {
		var kind byte
		start := len(data)
		switch {
		case e.codec == packCodecRaw && e.logical > bs:
			if direct {
				off, n := uint64(e.off), uint64(e.logical)
				if off > uint64(cut) || n > uint64(cut)-off {
					return nil, fmt.Errorf("remote: pack %s raw record outside body", id)
				}
				buf = snapshot[off : off+n : off+n]
			} else {
				buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
				if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
					return nil, err
				}
			}
			if sha256.Sum256(buf) != e.sha {
				return nil, fmt.Errorf("remote: pack %s record %x is corrupt", id, e.sha[:6])
			}
			g1, n := rawGrid(int64(e.off), int64(e.logical), align, rawLog)
			for k := range n {
				lo, hi := int64(0), g1-int64(e.off)
				if k > 0 {
					lo, hi = hi+(k-1)<<rawLog, hi+k<<rawLog
				}
				sum := sha256.Sum256(buf[lo:min(int64(e.logical), hi)])
				data = append(data, sum[:]...)
			}
			kind = remoteReadRaw
		case isBlockedCodec(e.codec):
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))
			tableBytes := packBlockHeader + n*packBlockEntry
			if tableBytes > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			data = slices.Grow(data, tableBytes)[:start+tableBytes]
			tbl := data[start:]
			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {
				return nil, err
			}
			if _, err := parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical); err != nil {
				return nil, fmt.Errorf("remote: pack %s record %x: %w", id, e.sha[:6], err)
			}
			kind = remoteReadTable
		case (e.codec == packCodecDict || e.codec == packCodecNativeDict) && cited[e.sha]:
			n := int(e.stored)
			data = slices.Grow(data, n)[:start+n]
			rec := data[start:]
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			kind = remoteReadRecord
		default:
			continue
		}
		head = binary.LittleEndian.AppendUint64(head, e.off)
		head = append(head, kind, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(len(data)-start))
		count++
	}
	if count == 0 {
		return nil, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(count))
	return append(head, data...), nil
}

func TestMA1279FusedSnapshotProof(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	for _, lane := range []string{"raw", "blocked", "native"} {
		t.Run(lane, func(t *testing.T) {
			corpus := map[string][]byte{"first": b5Text(121100, 3<<20), "second": b5Text(121101, 2<<20)}
			if lane == "raw" {
				for k, path := range map[string]string{"first": "../../lr430/inputs/curl-8.14.1.tar.gz", "second": "../../lr442/inputs/pingora-0.6.0.tar.gz", "third": "../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz"} {
					data, e := os.ReadFile(path)
					mustOK(t, e)
					corpus[k] = data
				}
			}
			var root string
			if lane == "native" {
				root = df23Native(t, corpus)
			} else {
				root = t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				b5PutAll(t, s, corpus)
				mustOK(t, s.Close())
				if lane == "blocked" {
					b5Repack(t, root, repackOptions{BlockLog: 14, TargetBytes: 4 << 20})
				}
				_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, e)
			}
			s, e := OpenStore(root)
			mustOK(t, e)
			type pack struct {
				f        *os.File
				info     packInfo
				snapshot []byte
			}
			var files []pack
			for _, p := range s.packSnap().packs {
				if p.tier == tierCold {
					f, e := os.Open(p.path)
					mustOK(t, e)
					if p.size > remotePartBytes {
						f.Close()
						t.Fatal("unexpected large pack in bounded snapshot fixture", p.size)
					}
					data, e := io.ReadAll(io.NewSectionReader(f, 0, p.size))
					mustOK(t, e)
					if int64(len(data)) != p.size {
						t.Fatal("snapshot length differs")
					}
					files = append(files, pack{f, p, data})
				}
			}
			if len(files) == 0 {
				t.Fatal("no cold packs")
			}
			captured := int64(0)
			for _, p := range files {
				captured += int64(len(p.snapshot))
			}
			var expected [][]byte
			for pair := 0; pair < 6; pair++ {
				for slot := 0; slot < 3; slot++ {
					mode := (pair + slot) % 3
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					cpuStart, t0 := ma1279CPU(), time.Now()
					var out [][]byte
					for _, p := range files {
						for _, align := range []int64{0, 8193} {
							var got [32]byte
							var raw []byte
							var e error
							if mode == 0 {
								got = sha256.Sum256(p.snapshot)
								raw, e = buildRemoteReadIndex(bytes.NewReader(p.snapshot), p.info.size, p.info.id, align)
							} else {
								raw, e = ma1279Build(p.snapshot, p.info.id, align, mode == 2, &got)
							}
							mustOK(t, e)
							out = append(out, raw, got[:])
						}
					}
					cpu, wall := ma1279CPU()-cpuStart, time.Since(t0)
					runtime.ReadMemStats(&b)
					if pair == 0 && slot == 0 {
						expected = out
					} else {
						for i := range expected {
							if !bytes.Equal(out[i], expected[i]) {
								t.Fatal("index bytes changed", i)
							}
						}
					}
					rd, tab, dict, indexBytes := 0, 0, 0, 0
					hash := sha256.New()
					for _, raw := range out {
						if len(raw) == 0 || len(raw) == 32 {
							continue
						}
						indexBytes += len(raw)
						hash.Write(raw)
						ri, e := parseRemoteReadIndex(raw)
						mustOK(t, e)
						for _, entry := range ri.entries {
							switch entry.kind {
							case remoteReadRaw:
								rd++
							case remoteReadTable:
								tab++
							case remoteReadRecord:
								dict++
							}
						}
					}
					if lane == "raw" && rd == 0 || lane != "raw" && tab == 0 || lane == "native" && dict == 0 {
						t.Fatal("control not exercised", rd, tab, dict)
					}
					t.Logf("lane=%s pair=%d mode=%d packs=%d raw=%d tables=%d dicts=%d index_bytes=%d cpu=%d wall=%d alloc=%d mallocs=%d sha=%x captured=%d", lane, pair, mode, len(files), rd, tab, dict, indexBytes, cpu, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, hash.Sum(nil), captured)
				}
			}
			for _, p := range files {
				mustOK(t, p.f.Close())
			}
			mustOK(t, s.Close())
			backend := newDF22Remote(t)
			s = df23Offload(t, root, backend, "")
			h, signer := newTestServerAndSignerFor(t, s)
			srv := httptest.NewServer(h)
			for k, body := range corpus {
				for i := 0; i < 8; i++ {
					a := len(body)/2 + i*114876%int(len(body)/3)
					r := doSignedRequest(t, srv.Client(), srv.URL, signer, "GET", "/b/"+k, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a, a+4095)})
					got, e := io.ReadAll(r.Body)
					r.Body.Close()
					mustOK(t, e)
					if r.StatusCode != 206 || !bytes.Equal(got, body[a:a+4096]) {
						t.Fatal("signed bytes changed", k, i)
					}
				}
			}
			srv.Close()
			mustOK(t, s.Close())
			closeRemoteStore(root)
		})
	}
}
