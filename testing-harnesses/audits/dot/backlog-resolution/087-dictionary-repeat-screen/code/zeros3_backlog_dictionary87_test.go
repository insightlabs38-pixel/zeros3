package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type dictionary87Probe struct {
	bytes []byte
	tab   []uint32
}

func makeDictionary87Probe(d []byte, n, stride int) *dictionary87Probe {
	p := &dictionary87Probe{bytes: d, tab: make([]uint32, n)}
	for i := 0; i+8 <= len(d); i += stride {
		v := binary.LittleEndian.Uint64(d[i:])
		p.tab[dictionary87Hash(v, n)] = uint32(i + 1)
	}
	return p
}
func dictionary87Hash(v uint64, n int) uint32 { return uint32(v*0x9e3779b97f4a7c15>>32) & uint32(n-1) }
func (p *dictionary87Probe) worth(b []byte) bool {
	if p == nil {
		return false
	}
	need := len(b) / 16
	covered := 0
	for i := 0; i+8 <= len(b); {
		v := binary.LittleEndian.Uint64(b[i:])
		c := int(p.tab[dictionary87Hash(v, len(p.tab))]) - 1
		if c < 0 || binary.LittleEndian.Uint64(p.bytes[c:]) != v {
			i++
			continue
		}
		n := 8 + lzrcCommon(p.bytes[c+8:], b[i+8:], min(len(b)-i-8, len(p.bytes)-c-8))
		covered += n
		if covered >= need {
			return true
		}
		i += n
	}
	return false
}
func dictionary87Gzip(b []byte) []byte {
	var z bytes.Buffer
	w, _ := gzip.NewWriterLevel(&z, gzip.BestSpeed)
	w.Write(b)
	w.Close()
	return z.Bytes()
}
func dictionary87Members(b []byte) [][]byte {
	c := newCDCChunker(bytes.NewReader(b))
	defer c.release()
	var out [][]byte
	for {
		p, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		out = append(out, dictionary87Gzip(p))
	}
	return out
}
func dictionary87Records(mem [][]byte, n int) [][]byte {
	var out [][]byte
	var cur []byte
	for _, p := range mem {
		cur = append(cur, p...)
		if len(cur) >= n {
			out = append(out, cur)
			cur = nil
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}
func dictionary87CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func dictionary87Eval(t *testing.T, dict *packDict, items [][]byte) {
	t.Helper()
	if dict == nil {
		t.Fatal("paid native dictionary absent")
	}
	p4 := makeDictionary87Probe(dict.data, 4096, 4)
	p16 := makeDictionary87Probe(dict.data, 16384, 4)
	dcost := 2*int64(len(dict.stream)) + int64(len(nativeDictCopyMagic)) + 2*packRecordBytes
	t.Logf("dict_bytes=%d stream=%d paid_bytes=%d records=%d", len(dict.data), len(dict.stream), dcost, len(items))
	for _, name := range []string{"no_dict", "stock_dict", "screen4k", "screen16k", "oracle_parse"} {
		c := newPackCompressor()
		c.native = true
		c.blockLog = nativeBlockLog
		if name != "no_dict" {
			c.blk = dict
		}
		var bytesOut, logical int64
		var native, extra, compressed int
		var encCPU time.Duration
		dictValue := packDictValue{data: dict.data, model: dict.model, wins: newDictWins(dict.data)}
		at, cpu := time.Now(), dictionary87CPU()
		for _, data := range items {
			logical += int64(len(data))
			var out []byte
			var codec byte
			beforeEncode := dictionary87CPU()
			if name == "no_dict" || name == "stock_dict" {
				out, codec = c.encode(data)
			} else {
				screen := func(b []byte) bool {
					if lzrcWorthTrying(b) {
						return true
					}
					try := name == "oracle_parse" || name == "screen4k" && p4.worth(b) || name == "screen16k" && p16.worth(b)
					if try {
						extra++
					}
					return try
				}
				var ok bool
				out, ok = dictionary87EncodeNative(c, data, screen)
				if !ok {
					out, codec = c.encodeIndependent(data)
				} else if d, k := c.encodeIndependentBelow(data, len(out)); k == packCodecDeflate {
					out, codec = d, k
				} else {
					codec = packCodecNative
				}
			}
			encCPU += dictionary87CPU() - beforeEncode
			if codec == packCodecNative {
				native++
			}
			if codec != packCodecRaw {
				compressed++
			}
			bytesOut += int64(len(out)) + packRecordBytes
			// Native reader proves every whole record and block-table digest.
			get := func(id [32]byte) (packDictValue, error) {
				if id != dict.sha {
					return packDictValue{}, fmt.Errorf("wrong dictionary")
				}
				return dictValue, nil
			}
			if name == "no_dict" {
				get = nil
			}
			decoded, e := decodePackPayloadD(codec, out, uint32(len(data)), sha256.Sum256(data), nil, get, true)
			if e != nil || !bytes.Equal(decoded, data) {
				t.Fatal("native exact decode differs", name, e)
			}
		}
		elapsed, used := time.Since(at), dictionary87CPU()-cpu
		cost := int64(0)
		if name != "no_dict" {
			cost = dcost
		}
		t.Logf("arm=%s logical=%d record_bytes=%d dict_cost=%d total=%d native_records=%d additional_screen=%d compressed_records=%d encode_cpu=%s elapsed_including_verify=%s cpu_including_verify=%s", name, logical, bytesOut, cost, bytesOut+cost, native, extra, compressed, encCPU, elapsed, used)
	}
}
func TestBacklogDictionary87(t *testing.T) {
	root := os.Getenv("ZEROS3_DICT87_ROOT")
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	if len(files) < 5 {
		t.Fatal("actual historical source files missing")
	}
	var training [][]byte
	var trainText []byte
	for _, file := range files[:2] {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		if len(trainText) == 0 {
			trainText = b[:min(len(b), 64<<10)]
		}
		training = append(training, dictionary87Members(b)...)
	}
	// Pay for a mixed prospective dictionary constructed entirely from disjoint
	// actual compressed members and real text. Selection is a distinct test.
	d := bytes.Clone(trainText)
	// Evenly choose training compressed members with exact content; no holdout bytes.
	for i := 0; len(d) < 128<<10 && i < 16; i++ {
		p := training[i*len(training)/16]
		d = append(d, p[:min(len(p), (128<<10)-len(d))]...)
	}
	dict := newNativeDict(d, nil)
	if dict == nil {
		t.Fatal("mixed authentic dictionary not compressible")
	}
	var held [][]byte
	for _, file := range files[2:] {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		held = append(held, dictionary87Records(dictionary87Members(b), 128<<10)...)
	}
	if len(held) == 0 {
		t.Fatal("no held compressed members")
	}
	t.Run("actual-held-gzip-members", func(t *testing.T) { dictionary87Eval(t, dict, held) })
	var opaque [][]byte
	files2, _ := filepath.Glob(filepath.Join(root, "dex77-corpus", "*.apk"))
	slices.Sort(files2)
	for _, f := range files2 {
		b, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		for k := 0; k < 8; k++ {
			o := k * len(b) / 8
			opaque = append(opaque, b[o:min(len(b), o+128<<10)])
		}
	}
	t.Run("actual-opaque-archives", func(t *testing.T) { dictionary87Eval(t, dict, opaque) })
	rng := rand.New(rand.NewPCG(87, 76))
	var random [][]byte
	for range 12 {
		b := make([]byte, 128<<10)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		random = append(random, b)
	}
	t.Run("random-control", func(t *testing.T) { dictionary87Eval(t, dict, random) })
}

func dictionary87EncodeNative(c *packCompressor, data []byte, screen func([]byte) bool) ([]byte, bool) {
	bs := 1 << c.blockLog
	n := (len(data) + bs - 1) / bs
	if len(data) == 0 || n > 0xffff {
		return nil, false
	}
	if c.lz == nil {
		c.lz = newLZRCEncoder()
	}
	var dsha [32]byte
	if d := c.blk; d != nil && d.model != nil {
		dsha = d.sha
		if !c.lzSet || c.lzFor != d {
			c.lz.setDict(d.data, d.model)
			c.lzFor, c.lzSet = d, true
		}
	} else if !c.lzSet || c.lzFor != nil {
		c.lz.setDict(nil, nil)
		c.lzFor, c.lzSet = nil, true
	}
	limit := len(data) - max(1, len(data)/16)
	tbl := packBlockHeader + n*packBlockEntry
	if tbl >= limit {
		return nil, false
	}
	out := slices.Grow(c.bbuf[:0], tbl+len(data))[:tbl]
	out[0], out[1] = c.blockLog, packCoderLZRC
	binary.LittleEndian.PutUint16(out[2:4], uint16(n))
	copy(out[4:36], dsha[:])
	for i := range n {
		blk := data[i*bs : min(len(data), (i+1)*bs)]
		start := len(out)
		sum := sha256.Sum256(blk)
		var l uint32
		ok := false
		if d := c.blk; i == 0 && d != nil && d.trial != nil && d.trialLog == c.blockLog {
			if t, hit := d.trial[sum]; hit {
				if ok = t != nil; ok {
					out = append(out, t...)
				}
				goto coded
			}
		}
		if screen(blk) {
			out, ok = c.lz.encodeBlock(out, blk, len(blk)-1)
		}
	coded:
		if ok {
			l = uint32(len(out) - start)
		} else {
			out = append(out[:start], blk...)
			l = uint32(len(blk)) | packBlockRaw
		}
		e := out[packBlockHeader+i*packBlockEntry:]
		binary.LittleEndian.PutUint32(e, l)
		copy(e[4:36], sum[:])
		if len(out) > limit {
			c.bbuf = out
			return nil, false
		}
	}
	c.bbuf = out
	return out, true
}
