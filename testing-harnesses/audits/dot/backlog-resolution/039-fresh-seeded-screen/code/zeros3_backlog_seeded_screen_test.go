package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"testing"
	"time"
)

// Exact DF102/LR preregistered dictionary-seeded screen, stride 8.
// It is additional to the stock screen, not a replacement.
func backlogSeededRepeat(dict, b []byte, win *[]byte) bool {
	var tab [1 << 12]int32
	w := append(append((*win)[:0], dict...), b...)
	*win = w
	for i := 0; i+8 <= len(dict); i += 8 {
		v := binary.LittleEndian.Uint64(w[i:])
		tab[uint32(v*0x9E3779B97F4A7C15>>52)&(1<<12-1)] = int32(i + 1)
	}
	need, covered := len(b)/16, 0
	for i := len(dict); i+8 <= len(w); {
		v := binary.LittleEndian.Uint64(w[i:])
		h := uint32(v*0x9E3779B97F4A7C15>>52) & (1<<12 - 1)
		c := int(tab[h]) - 1
		tab[h] = int32(i + 1)
		if c < 0 || binary.LittleEndian.Uint64(w[c:]) != v {
			i++
			continue
		}
		n := 8 + lzrcCommon(w[c+8:], w[i+8:], len(w)-i-8)
		covered += n
		if covered >= need {
			return true
		}
		i += n
	}
	return false
}

func TestBacklogFreshSeededScreen(t *testing.T) {
	images := []string{"/usr/share/wallpapers/Next/contents/images/7680x2160.png", "/usr/share/wallpapers/Next/contents/images/5120x2880.png", "/usr/share/wallpapers/Next/contents/images_dark/7680x2160.png"}
	archives := []string{"/usr/share/java/pdfbox-1.8.16.jar", "/usr/share/kicad/resources/images.tar.gz"}
	mixed := []string{images[1], archives[0], "/usr/share/doc/libboost-thread1.83.0/copyright", "/usr/share/doc/chromium/copyright"}
	for _, shape := range []struct {
		name  string
		paths []string
	}{{"images", images}, {"archives", archives}, {"mixed", mixed}} {
		t.Run(shape.name, func(t *testing.T) {
			var batch []compactCandidate
			chunks := map[[32]byte][]byte{}
			for _, path := range shape.paths {
				f, e := os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				c := newCDCChunker(f)
				for {
					p, e := c.nextView()
					if e == io.EOF {
						break
					}
					if e != nil {
						t.Fatal(e)
					}
					h := sha256.Sum256(p)
					if _, ok := chunks[h]; !ok {
						chunks[h] = bytes.Clone(p)
						batch = append(batch, compactCandidate{sum: h, size: int64(len(p))})
					}
				}
				c.release()
				f.Close()
			}
			d := selectNativeDict(batch, func(h [32]byte) ([]byte, error) { return chunks[h], nil }, packDictMaxBytes)
			var dict []byte
			enc := newLZRCEncoder()
			if d != nil && d.model != nil {
				dict = d.data
				enc.setDict(dict, d.model)
			} else {
				enc.setDict(nil, nil)
			}
			pc := newPackCompressor()
			var win []byte
			var logical, stock, seeded, gain, passed, extra, blocks, stockNS, extraNS, baseParseNS, extraParseNS int64
			for _, row := range batch {
				plain := chunks[row.sum]
				logical += int64(len(plain))
				bs := 1 << nativeBlockLog
				nb := (len(plain) + bs - 1) / bs
				a, b := packBlockHeader+nb*packBlockEntry, packBlockHeader+nb*packBlockEntry
				for i := 0; i < len(plain); i += bs {
					blk := plain[i:min(len(plain), i+bs)]
					blocks++
					start := time.Now()
					p0 := lzrcWorthTrying(blk)
					stockNS += time.Since(start).Nanoseconds()
					p1 := p0
					if !p0 && len(dict) > 0 {
						start = time.Now()
						p1 = backlogSeededRepeat(dict, blk, &win)
						extraNS += time.Since(start).Nanoseconds()
					}
					if p0 {
						passed++
					}
					if p1 && !p0 {
						extra++
					}
					sa, sb := len(blk), len(blk)
					if p1 {
						start = time.Now()
						o, ok := enc.encodeBlock(nil, blk, len(blk)-1)
						dt := time.Since(start).Nanoseconds()
						if p0 {
							baseParseNS += dt
						} else {
							extraParseNS += dt
						}
						if ok {
							sb = len(o)
							if p0 {
								sa = sb
							} else {
								gain += int64(len(blk) - sb)
							}
						}
					}
					a += sa
					b += sb
				}
				dfl, codec := pc.encodeIndependent(plain)
				alt := len(plain)
				if codec == packCodecDeflate {
					alt = len(dfl)
				}
				lim := len(plain) - max(1, len(plain)/16)
				if a > lim || a >= alt {
					a = alt
				}
				if b > lim || b >= alt {
					b = alt
				}
				stock += int64(a)
				seeded += int64(b)
			}
			t.Logf("family=%s chunks=%d blocks=%d logical=%d dict=%d stock=%d seeded=%d extra-blocks=%d stock-pass=%d block-gain=%d stock-screen-ns=%d extra-screen-ns=%d stock-parse-ns=%d extra-parse-ns=%d", shape.name, len(batch), blocks, logical, len(dict), stock, seeded, extra, passed, gain, stockNS, extraNS, baseParseNS, extraParseNS)
		})
	}
}
