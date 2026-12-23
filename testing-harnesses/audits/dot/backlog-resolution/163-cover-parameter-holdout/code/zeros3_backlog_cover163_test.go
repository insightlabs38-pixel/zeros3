package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func cover163Train(recs [][]byte, budget, k, d int) []byte {
	hbits := 20
	if budget > packDictMaxBytes {
		hbits = 22 // a larger sample needs a larger d-mer table
	}
	hash := func(b []byte) uint32 {
		var v uint64
		switch d {
		case 4:
			v = uint64(binary.LittleEndian.Uint32(b))
		case 8:
			v = binary.LittleEndian.Uint64(b)
		case 12:
			v = binary.LittleEndian.Uint64(b) ^ uint64(binary.LittleEndian.Uint32(b[8:]))*0xD6E8FEB86659FD93
		default:
			panic("unsupported experiment")
		}
		return uint32(v * 0x9E3779B97F4A7C15 >> (64 - hbits))
	}
	if len(recs) >= 1<<16 {
		recs = recs[:1<<16-1]
	}
	n := 0
	for _, r := range recs {
		n += len(r)
	}
	if n < k || budget < 1<<10 {
		return nil
	}
	freq := make([]uint16, 1<<hbits) // records holding the d-mer (a record counts once)
	last := make([]uint16, 1<<hbits) // last record to count it, plus one
	buf := make([]byte, 0, n)
	for ri, r := range recs {
		for i := 0; i+d <= len(r); i++ {
			if h := hash(r[i:]); last[h] != uint16(ri+1) {
				last[h] = uint16(ri + 1)
				freq[h]++
			}
		}
		buf = append(buf, r...)
	}
	seg := last // reused: occurrences of each d-mer in the sliding segment
	clear(seg)
	dict := make([]byte, budget)
	tail := budget
	epochs := max(1, budget/k)
	size := max(k, len(buf)/epochs)
	for pass := 0; pass < 4 && tail > 0; pass++ {
		for e := 0; e < epochs && tail > 0; e++ {
			lo, hi := e*size, min(len(buf), (e+1)*size)
			if hi-lo < k {
				continue
			}
			var score, best uint64
			at := -1
			for i := lo; i+d <= hi; i++ {
				h := hash(buf[i:])
				if seg[h] == 0 {
					score += uint64(freq[h])
				}
				seg[h]++
				if i-lo >= k-d+1 {
					o := hash(buf[i-(k-d+1):])
					if seg[o]--; seg[o] == 0 {
						score -= uint64(freq[o])
					}
				}
				if i-lo >= k-d && score > best {
					best, at = score, i-(k-d)
				}
			}
			for i := max(lo, hi-k); i+d <= hi; i++ {
				seg[hash(buf[i:])] = 0
			}
			if at < 0 {
				continue
			}
			s := buf[at : at+k]
			for i := 0; i+d <= len(s); i++ {
				freq[hash(s[i:])] = 0
			}
			m := min(len(s), tail)
			copy(dict[tail-m:tail], s[len(s)-m:])
			tail -= m
		}
	}
	if budget-tail < 1<<10 {
		return nil
	}
	return dict[tail:]
}

func TestBacklogCover163(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, fam := range []struct {
		name, path string
		offset     int
	}{
		{"source", "base139/zeros3.go", 0},
		{"json", "ingest84/corpus/real-cldr-crd-concat", 8 << 20},
		{"elf", "exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3", 4 << 20},
	} {
		t.Run(fam.name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, fam.path))
			if e != nil {
				t.Fatal(e)
			}
			var train, rows [][]byte
			var batch []compactCandidate
			known := map[[32]byte][]byte{}
			for i := 0; i < 48; i++ {
				off := fam.offset + i*(64<<10)
				if off+64<<10 > len(b) {
					t.Fatal("actual sample size")
				}
				q := b[off : off+64<<10]
				if i%3 == 0 {
					train = append(train, q)
					continue
				}
				h := sha256.Sum256(q)
				if known[h] == nil {
					known[h] = q
					rows = append(rows, q)
					batch = append(batch, compactCandidate{sum: h, size: int64(len(q))})
				}
			}
			if len(rows) < 28 {
				t.Fatal("actual distinct held blocks")
			}
			original := coverPackDict(train, packDictMaxBytes)
			same := cover163Train(train, packDictMaxBytes, 1024, 8)
			if !bytes.Equal(original, same) {
				t.Fatal("trainer control mismatch")
			}
			// Include current adaptive in-pack dictionary as a tighter actual native reference.
			selectionAt, selectionCPU := time.Now(), heat93CPU()
			current := selectNativeDict(batch, func(h [32]byte) ([]byte, error) { return known[h], nil }, nativeDictMaxBytes)
			t.Logf("native selection wall=%s CPU=%s", time.Since(selectionAt), heat93CPU()-selectionCPU)
			for _, arm := range []struct {
				name string
				k, d int
			}{{"reset", 0, 0}, {"native-selected", 0, 0}, {"k512-d8", 512, 8}, {"k1024-d8", 1024, 8}, {"k2048-d8", 2048, 8}, {"k1024-d4", 1024, 4}, {"k2048-d12", 2048, 12}} {
				t.Run(arm.name, func(t *testing.T) {
					var d *packDict
					at, cpu := time.Now(), heat93CPU()
					if arm.name == "native-selected" {
						d = current
					} else if arm.k != 0 {
						d = newNativeDict(cover163Train(train, packDictMaxBytes, arm.k, arm.d), batch)
					}
					trainCPU := heat93CPU() - cpu
					trainWall := time.Since(at)
					if arm.k != 0 && d == nil {
						t.Skip("trainer produced no accepted native stream")
					}
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					comp := newPackCompressor()
					comp.native = true
					comp.blockLog = nativeBlockLog
					comp.num = packNumeric
					comp.blk = d
					p, e := s.newPackBuilder(tierCold, nil, len(batch)+2)
					if e != nil {
						t.Fatal(e)
					}
					if d != nil {
						p.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
					}
					at, cpu = time.Now(), heat93CPU()
					for i, q := range rows {
						z, codec := comp.encode(q)
						p.addEncoded(batch[i].sum, len(q), z, codec)
					}
					if d != nil {
						p.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
					}
					path, _, e := p.Finish()
					if e != nil {
						t.Fatal(e)
					}
					w, c := time.Since(at), heat93CPU()-cpu
					info, es, e := verifyPackFile(path)
					if e != nil {
						t.Fatal(e)
					}
					count := 0
					for _, x := range es {
						if isPackDict(x.codec) {
							continue
						}
						if known[x.sha] == nil {
							t.Fatal("digest identity")
						}
						count++
					}
					if count != len(rows) {
						t.Fatal("row count")
					}
					ctxBytes := 0
					if d != nil {
						ctxBytes = len(d.data)
					}
					t.Logf("family=%s mode=%s records=%d context=%d pack=%d train_cpu=%s train_wall=%s encode_cpu=%s encode_wall=%s", fam.name, arm.name, count, ctxBytes, info.size, trainCPU, trainWall, c, w)
				})
			}
		})
	}
}
