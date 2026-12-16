#!/usr/bin/env python3
"""Applies the F44 lab prototype (pack codec 8, byte planes + DEFLATE) to zeros3.go at the pin. Each edit must
match exactly once."""
import sys
p = sys.argv[1]
s = open(p).read()
def rep(old, new):
    global s
    assert s.count(old) == 1, (s.count(old), old[:80])
    s = s.replace(old, new)
rep("""	packCodecNativeDict = byte(7) // LZRC pack dictionary (DF23)
""", """	packCodecNativeDict = byte(7) // LZRC pack dictionary (DF23)
	// packCodecPlanes (F44 lab) is a record of fixed-width words (the float tensors of model files and KV caches)
	// stored as its byte planes: payload[0] is the word width w (2 or 4); the rest is raw DEFLATE of the planes
	// (bytes i%w==0, then i%w==1, ...; the n%w tail bytes last, in order). Store feature packPlanesFeature.
	packCodecPlanes = byte(8)
""")
rep("""	packPresetFeature   = "packlocaldict"
""", """	packPresetFeature   = "packlocaldict"
	// packPlanesFeature (F44 lab) is the store feature a pack holding a codec 8 record needs: builds without it
	// refuse the store.
	packPlanesFeature = "packplanes"
""")
rep("""	case packCodecPreset:
		ok = stored > 0 && stored < logical && logical <= packPresetMaxRecord
	default:
		return fmt.Errorf("unsupported codec %d", codec)""", """	case packCodecPreset:
		ok = stored > 0 && stored < logical && logical <= packPresetMaxRecord
	case packCodecPlanes:
		ok = stored > 1 && stored < logical
	default:
		return fmt.Errorf("unsupported codec %d", codec)""")
rep("""	} else if codec == packCodecNativeDict {
		d, err := decodeNativeDict(stored, logical, sum)""", """	} else if codec == packCodecPlanes {
		if cap(dst) < int(logical) {
			dst = make([]byte, logical)
		}
		data = dst[:logical]
		if err := decodePlanesPayload(data, stored); err != nil {
			return nil, fmt.Errorf("chunk %x: planes payload is malformed (%w)", sum, errChunkCorrupt)
		}
	} else if codec == packCodecNativeDict {
		d, err := decodeNativeDict(stored, logical, sum)""")
rep("""	// hw and hbuf are the Huffman-only attempt for records level 6 leaves nearly raw (DF110, packEntropyRetry)
	hw   *flate.Writer
	hbuf packCompressorBuf
""", """	// hw and hbuf are the Huffman-only attempt for records level 6 leaves nearly raw (DF110, packEntropyRetry)
	hw   *flate.Writer
	hbuf packCompressorBuf
	// planes (F44 lab) also tries codec 8 on records DEFLATE leaves nearly raw; set only by pack builders
	planes bool
	sbuf   []byte
	plbuf  packCompressorBuf
	pbest  []byte
""")
rep("""func (c *packCompressor) encodeIndependentBelow(data []byte, below int) ([]byte, byte) {
	c.out.b, c.out.limit""", """func (c *packCompressor) encodeIndependentBelow(data []byte, below int) ([]byte, byte) {
	out, codec := c.encodeIndependentBelowStd(data, below)
	if !c.planes || len(data) < 4096 {
		return out, codec
	}
	inc := len(out)
	if codec == packCodecRaw {
		inc = len(data)
	}
	if inc <= len(data)-len(data)/4 { // DEFLATE already saves a quarter: not a float-like record
		return out, codec
	}
	if p := c.encodePlanes(data, min(inc, below)); p != nil {
		return p, packCodecPlanes
	}
	return out, codec
}

// encodePlanes (F44 lab) codes data as codec 8 at word widths 4 and 2 and returns the shortest payload shorter
// than below that also saves 1/16, or nil. Level 6 first, then Huffman-only when level 6 leaves 7/8.
func (c *packCompressor) encodePlanes(data []byte, below int) []byte {
	limit := min(below-1, len(data)-max(1, len(data)/16))
	if limit <= 1 {
		return nil
	}
	c.pbest = c.pbest[:0]
	for _, w := range [2]int{4, 2} {
		// screen: the planes' order-0 entropy must promise 1/16 below the incumbent (one histogram pass), so
		// incompressible and non-word records cost little
		if planesEntropy(data, w) >= limit-limit/16 {
			continue
		}
		c.sbuf = planesShuffle(c.sbuf[:0], data, w)
		for _, huff := range [2]bool{false, true} {
			fw := c.fw
			if huff {
				if c.hw == nil {
					c.hw, _ = flate.NewWriter(io.Discard, flate.HuffmanOnly)
				}
				fw = c.hw
			}
			c.plbuf.b, c.plbuf.limit = append(c.plbuf.b[:0], byte(w)), limit
			fw.Reset(&c.plbuf)
			_, err := fw.Write(c.sbuf)
			if err == nil {
				err = fw.Close()
			}
			if err == nil {
				c.pbest = append(c.pbest[:0], c.plbuf.b...)
				limit = len(c.pbest) - 1
			}
			if huff || (err == nil && !packEntropyRetry(len(c.plbuf.b), len(data))) {
				break
			}
		}
	}
	if len(c.pbest) == 0 {
		return nil
	}
	return c.pbest
}

// planesEntropy is the order-0 entropy in bytes of data's byte planes of width w (tail bytes counted at 8 bits).
func planesEntropy(data []byte, w int) int {
	var h [4][256]int
	m := len(data) - len(data)%w
	for i := 0; i < m; i += w {
		for j := 0; j < w; j++ {
			h[j][data[i+j]]++
		}
	}
	bits := float64(8 * (len(data) - m))
	for j := 0; j < w; j++ {
		n := float64(m / w)
		for _, c := range h[j] {
			if c > 0 {
				bits -= float64(c) * math.Log2(float64(c)/n)
			}
		}
	}
	return int(bits / 8)
}

// planesShuffle appends data's byte planes of width w (then the n%w tail) to dst.
func planesShuffle(dst, data []byte, w int) []byte {
	m := len(data) - len(data)%w
	for j := 0; j < w; j++ {
		for i := j; i < m; i += w {
			dst = append(dst, data[i])
		}
	}
	return append(dst, data[m:]...)
}

// decodePlanesPayload inflates a codec 8 payload into exactly len(dst) bytes of planes and restores word order.
func decodePlanesPayload(dst, stored []byte) error {
	w := int(stored[0])
	if w != 2 && w != 4 {
		return fmt.Errorf("planes: word width %d", w)
	}
	tmp := make([]byte, len(dst))
	if err := inflateExact(tmp, stored[1:], nil); err != nil {
		return err
	}
	m := len(dst) - len(dst)%w
	k := m / w
	for j := 0; j < w; j++ {
		pl := tmp[j*k : (j+1)*k]
		for i, b := range pl {
			dst[i*w+j] = b
		}
	}
	copy(dst[m:], tmp[m:])
	return nil
}

// packPlanesOn (F44 lab) lets pack builders write codec 8 records.
var packPlanesOn bool

func (c *packCompressor) encodeIndependentBelowStd(data []byte, below int) ([]byte, byte) {
	c.out.b, c.out.limit""")
rep("""	b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), comp: comp, entries: make([]packEntry, 0, capacity), off: packHeaderSize, v2: s.packFormatV2()}
""", """	if comp != nil {
		comp.planes = packPlanesOn
	}
	b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), comp: comp, entries: make([]packEntry, 0, capacity), off: packHeaderSize, v2: s.packFormatV2()}
""")
rep("""			c.blockLog, c.blk, c.preset, c.native, c.carry = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native, tmpl.carry
			return c""", """			c.blockLog, c.blk, c.preset, c.native, c.carry = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native, tmpl.carry
			c.planes = packPlanesOn
			return c""")
rep("""				c.blk, c.dfor, c.preset, c.native, c.carry = nil, nil, false, false, nil
				stageCompressors.Put(c)""", """				c.blk, c.dfor, c.preset, c.native, c.carry, c.planes = nil, nil, false, false, nil, false
				stageCompressors.Put(c)""")
rep("""	var v2, native, bigDict, blocked, preset bool
	for _, e := range entries {
		v2 = v2 || e.v2""", """	var v2, native, bigDict, blocked, preset, planes bool
	for _, e := range entries {
		v2 = v2 || e.v2
		planes = planes || e.codec == packCodecPlanes""")
rep("""}{{v2, packHeaderV2Feature}, {native, packNativeFeature}, {bigDict, nativeDictFeature}, {blocked, packBlockedFeature}, {preset, packPresetFeature}} {""",
    """}{{v2, packHeaderV2Feature}, {native, packNativeFeature}, {bigDict, nativeDictFeature}, {blocked, packBlockedFeature}, {preset, packPresetFeature}, {planes, packPlanesFeature}} {""")
rep("""		return x != packBlockedFeature && x != packPresetFeature && x != packNativeFeature && x != nativeDictFeature && x != packHeaderV2Feature && x != segHeaderV2Feature &&""",
    """		return x != packBlockedFeature && x != packPresetFeature && x != packNativeFeature && x != nativeDictFeature && x != packHeaderV2Feature && x != segHeaderV2Feature && x != packPlanesFeature &&""")
rep("""x != packHeaderV2Feature && x != segHeaderV2Feature && x != txnPubFeature {""", """x != packHeaderV2Feature && x != segHeaderV2Feature && x != txnPubFeature && x != packPlanesFeature {""")
rep("""	return &rawSampler{st: st, live: live, comp: newBlockCompressor(true, blockLog)}""", """	comp := newBlockCompressor(true, blockLog)
	comp.planes = packPlanesOn // F44 lab: the sampler prices what the builders will write
	return &rawSampler{st: st, live: live, comp: comp}""")
open(p, "w").write(s)
print("applied")
