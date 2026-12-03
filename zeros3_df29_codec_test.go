package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// DF29 codec panel: the restartable LZRC coder on pinned corpus objects at the
// cold record's 64 KiB blocks. Reports absolute stored bytes, encode and decode
// throughput and a digest of every emitted stream, so an encoder change can be
// checked for byte identity (or priced when it changes the parse). Run with
// DF29_DIR=<corpus> [DF29_MAX=<bytes per object>] [DF29_OUT=<jsonl>].
func TestDF29CodecPanel(t *testing.T) {
	dir := os.Getenv("DF29_DIR")
	if dir == "" {
		t.Skip("DF29_DIR not set (DF29 codec panel)")
	}
	limit := 8 << 20
	if v, err := strconv.Atoi(os.Getenv("DF29_MAX")); err == nil && v > 0 {
		limit = v
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	sort.Strings(names)
	var out *os.File
	if p := os.Getenv("DF29_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		out = f
	}
	const bs = 64 << 10
	for _, name := range names {
		base := filepath.Base(name)
		if len(base) > 5 && base[:5] == "wire-" {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil || len(data) == 0 {
			continue
		}
		data = data[:min(len(data), limit)]
		e := newLZRCEncoder()
		if v, err := strconv.Atoi(os.Getenv("DF29_DEPTH")); err == nil {
			e.Depth = v
		}
		if v, err := strconv.Atoi(os.Getenv("DF29_NICE")); err == nil {
			e.Nice = v
		}
		e.setDict(nil, nil)
		var streams [][]byte
		var blocks [][]byte
		var stored int
		h := sha256.New()
		t0 := time.Now()
		for i := 0; i < len(data); i += bs {
			blk := data[i:min(len(data), i+bs)]
			var enc []byte
			ok := false
			if lzrcWorthTrying(blk) {
				enc, ok = e.encodeBlock(nil, blk, len(blk)-1)
			}
			if !ok {
				stored += len(blk)
				h.Write([]byte{0})
				continue
			}
			stored += len(enc)
			h.Write(enc)
			streams = append(streams, enc)
			blocks = append(blocks, blk)
		}
		encWall := time.Since(t0)
		win := make([]byte, bs)
		reps := 0
		t1 := time.Now()
		var coded int
		for time.Since(t1) < 300*time.Millisecond || reps == 0 {
			coded = 0
			for k, s := range streams {
				var m lzrcModel
				m.reset()
				w := win[:len(blocks[k])]
				if err := lzrcDecode(w, 0, s, &m); err != nil {
					t.Fatalf("%s: %v", base, err)
				}
				if reps == 0 && string(w) != string(blocks[k]) {
					t.Fatalf("%s: block %d differs", base, k)
				}
				coded += len(w)
			}
			reps++
		}
		decWall := time.Since(t1) / time.Duration(reps)
		rec := map[string]any{
			"object": base, "bytes": len(data), "stored": stored,
			"enc_mbs": float64(len(data)) / encWall.Seconds() / 1e6,
			"dec_mbs": float64(coded) / max(decWall.Seconds(), 1e-9) / 1e6, "coded_bytes": coded,
			"streams_sha256": hex.EncodeToString(h.Sum(nil))[:16], "go": runtime.Version(),
		}
		b, _ := json.Marshal(rec)
		t.Log(string(b))
		if out != nil {
			out.Write(append(b, '\n'))
		}
	}
}

// TestDF29EncoderBlocksIndependent: a block's stream does not depend on the
// blocks the encoder coded before it (the match finder's generation-tagged
// heads must read stale entries as the dictionary snapshot), including across
// the generation reset, with and without a dictionary.
func TestDF29EncoderBlocksIndependent(t *testing.T) {
	rnd := uint64(1)
	gen := func(n int, alpha byte) []byte {
		b := make([]byte, n)
		for i := range b {
			rnd = rnd*6364136223846793005 + 1442695040888963407
			b[i] = 'a' + byte(rnd>>40)%alpha
			if i > 64 && rnd>>60 < 6 {
				copy(b[i:], b[i-int(rnd>>50%64)-1:i])
			}
		}
		return b
	}
	dict := gen(4096, 8)
	blocks := [][]byte{gen(65536, 6), gen(3000, 4), gen(65536, 12), gen(17, 3), gen(40000, 6)}
	for _, d := range [][]byte{nil, dict} {
		var m *lzrcModel
		if d != nil {
			r, err := decodeNativeDict(mustLZRC(t, d), uint32(len(d)), sha256.Sum256(d))
			if err != nil {
				t.Fatal(err)
			}
			m = r.value.model
		}
		want := make([][]byte, len(blocks))
		for i, b := range blocks {
			e := newLZRCEncoder()
			e.setDict(d, m)
			want[i], _ = e.encodeBlock(nil, b, len(b)+len(b)/2+64)
		}
		e := newLZRCEncoder()
		e.setDict(d, m)
		for round := range 3 {
			if round == 2 {
				e.gen = math.MaxInt32 - 100000 // the next block resets the generation
			}
			for i := len(blocks) - 1; i >= 0; i-- {
				got, _ := e.encodeBlock(nil, blocks[i], len(blocks[i])+len(blocks[i])/2+64)
				if string(got) != string(want[i]) {
					t.Fatalf("dict %d round %d block %d: stream depends on earlier blocks", len(d), round, i)
				}
			}
		}
	}
}

func mustLZRC(t *testing.T, b []byte) []byte {
	s, ok := newLZRCEncoder().encodeBlock(nil, b, len(b)-1)
	if !ok {
		t.Fatal("dictionary did not compress")
	}
	return s
}

// TestDF29ParallelBlockDecode: an LZRC record decodes exactly whether its blocks are taken by helpers or
// serially (helpers exhausted), under concurrent decodes, and a damaged block fails the record with the
// first failing block's error.
func TestDF29ParallelBlockDecode(t *testing.T) {
	c := newBlockCompressor(true, 16)
	c.native = true
	_, in, _ := df16History(29, 250<<10)
	in = in[:250<<10] // four 64 KiB blocks, within the chunk size limit
	payload, ok := c.encodeNative(in)
	if !ok {
		t.Fatal("no LZRC record")
	}
	codec := byte(packCodecNative)
	payload = slices.Clone(payload)
	sum := sha256.Sum256(in)
	decode := func(p []byte) ([]byte, error) {
		return decodePackPayloadD(codec, p, uint32(len(in)), sum, nil, nil, true)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 4 {
				if got, err := decode(payload); err != nil || !bytes.Equal(got, in) {
					t.Errorf("concurrent decode: %v", err)
				}
			}
		})
	}
	wg.Wait()
	// No helper free: the caller decodes every block itself.
	for range cap(blockDecodeHelpers) {
		blockDecodeHelpers <- struct{}{}
	}
	got, err := decode(payload)
	for range cap(blockDecodeHelpers) {
		<-blockDecodeHelpers
	}
	if err != nil || !bytes.Equal(got, in) {
		t.Fatalf("serial decode: %v", err)
	}
	b, err := parsePackBlocksCodec(codec, payload, len(payload), uint32(len(in)))
	mustOK(t, err)
	bad := slices.Clone(payload)
	for _, i := range []int{len(b.lens) - 1, 1} {
		bad[b.offs[i]+int(b.lens[i]&^packBlockRaw)/2] ^= 0x40
	}
	if _, err := decode(bad); err == nil || !strings.Contains(err.Error(), "block 1") {
		t.Fatalf("damaged blocks 1 and %d: %v", len(b.lens)-1, err)
	}
}

// TestDF29BlockDecodePanel: per-record decode latency and process CPU of LZRC cold records (blocks of 64
// KiB, records of DF29_RECORD bytes, default 256 KiB = the CDC maximum) with block helpers free and with
// none free (the DF23 serial loop). DF29_DIR as TestDF29CodecPanel.
func TestDF29BlockDecodePanel(t *testing.T) {
	dir := os.Getenv("DF29_DIR")
	if dir == "" {
		t.Skip("DF29_DIR not set (DF29 block decode panel)")
	}
	rec := 256 << 10
	if v, err := strconv.Atoi(os.Getenv("DF29_RECORD")); err == nil && v > 0 {
		rec = v
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	sort.Strings(names)
	cpu := func() time.Duration {
		var ru syscall.Rusage
		syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
		return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
	}
	for _, name := range names {
		if strings.HasPrefix(filepath.Base(name), "wire-") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil || len(data) < rec {
			continue
		}
		data = data[:min(len(data), 4<<20)]
		c := newBlockCompressor(true, 16)
		c.native = true
		type record struct {
			p   []byte
			in  []byte
			sum [32]byte
		}
		var recs []record
		for i := 0; i+rec <= len(data); i += rec {
			if p, ok := c.encodeNative(data[i : i+rec]); ok {
				recs = append(recs, record{slices.Clone(p), data[i : i+rec], sha256.Sum256(data[i : i+rec])})
			}
		}
		if len(recs) == 0 {
			continue
		}
		row := map[string]any{"object": filepath.Base(name), "record": rec, "records": len(recs)}
		for _, mode := range []string{"serial", "parallel", "serial", "parallel"} {
			if mode == "serial" {
				for range cap(blockDecodeHelpers) {
					blockDecodeHelpers <- struct{}{}
				}
			}
			var lat []time.Duration
			c0, t0 := cpu(), time.Now()
			for range 3 {
				for _, r := range recs {
					s := time.Now()
					got, err := decodePackPayloadD(packCodecNative, r.p, uint32(len(r.in)), r.sum, nil, nil, true)
					lat = append(lat, time.Since(s))
					if err != nil || !bytes.Equal(got, r.in) {
						t.Fatalf("%s: %v", name, err)
					}
				}
			}
			wall, used := time.Since(t0), cpu()-c0
			if mode == "serial" {
				for range cap(blockDecodeHelpers) {
					<-blockDecodeHelpers
				}
			}
			slices.Sort(lat)
			row[mode+"_p50_us"] = lat[len(lat)/2].Microseconds()
			row[mode+"_p99_us"] = lat[len(lat)*99/100].Microseconds()
			row[mode+"_cpu_per_wall"] = used.Seconds() / wall.Seconds()
			row[mode+"_mbs"] = float64(3*len(recs)*rec) / wall.Seconds() / 1e6
		}
		b, _ := json.Marshal(row)
		t.Log(string(b))
		if p := os.Getenv("DF29_OUT"); p != "" {
			if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
				f.Write(append(b, '\n'))
				f.Close()
			}
		}
	}
}

// TestDF29FrameGains reports, for the delta records of a store, each frame's program bytes, its stored
// payload and its LZRC payload: DF29_FRAMES=<store dir>:<object file>,<object file>,...
func TestDF29FrameGains(t *testing.T) {
	spec := os.Getenv("DF29_FRAMES")
	if spec == "" {
		t.Skip("DF29_FRAMES not set")
	}
	dir, files, _ := strings.Cut(spec, ":")
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	for _, f := range strings.Split(files, ",") {
		data, err := os.ReadFile(f)
		mustOK(t, err)
		rec, err := s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		seq := newPieceSeq(s.newAuthCtx(), rec.Pieces)
		blob := make([]byte, seq.size)
		_, err = seq.ReadAt(blob, 0)
		mustOK(t, err)
		h, _, err := xdParseHeader(blob)
		mustOK(t, err)
		for i, fr := range h.frames {
			p := blob[fr.poff : fr.poff+fr.plen]
			if fr.mode&xdModeDict != 0 || fr.mode&xdModeLZRC != 0 {
				continue
			}
			prog := p
			if fr.mode&xdModeDeflate != 0 {
				prog, err = xdInflateDict(p, nil, 1<<30)
				mustOK(t, err)
			}
			lz, lzUS, defUS := len(p), 0.0, 0.0
			if z := xdLZRCPayload(prog, nil, len(p)); z != nil {
				lz = len(z)
				t0 := time.Now()
				for range 5 {
					_, err = xdLZRCDecode(z, nil, int64(len(prog)))
				}
				lzUS = float64(time.Since(t0).Microseconds()) / 5
				mustOK(t, err)
			}
			if fr.mode&xdModeDeflate != 0 {
				t0 := time.Now()
				for range 5 {
					_, err = xdInflateDict(p, nil, int64(len(prog)))
				}
				defUS = float64(time.Since(t0).Microseconds()) / 5
				mustOK(t, err)
			}
			b, _ := json.Marshal(map[string]any{"object": filepath.Base(f), "size": len(data), "frame": i, "span": fr.span, "mode": fr.mode, "prog": len(prog), "stored": len(p), "lzrc": lz, "lzrc_us": lzUS, "deflate_us": defUS})
			if out := os.Getenv("DF29_OUT"); out != "" {
				if w, err := os.OpenFile(out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
					w.Write(append(b, '\n'))
					w.Close()
				}
			}
		}
	}
}

// TestDF29ReplayPanel replays the delta contents of a store whole (a fresh authority context per read, so
// nothing is cached) with block decode helpers free and with none free:
// DF29_REPLAY=<store dir>:<object file>,... ; DF29_N reads per mode (default 5).
func TestDF29ReplayPanel(t *testing.T) {
	spec := os.Getenv("DF29_REPLAY")
	if spec == "" {
		t.Skip("DF29_REPLAY not set")
	}
	dir, files, _ := strings.Cut(spec, ":")
	n, _ := strconv.Atoi(os.Getenv("DF29_N"))
	n = max(n, 5)
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	for _, f := range strings.Split(files, ",") {
		data, err := os.ReadFile(f)
		mustOK(t, err)
		sha := sha256.Sum256(data)
		rec, err := s.authLoad(sha)
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		row := map[string]any{"store": dir, "object": filepath.Base(f), "size": len(data), "depth": rec.Depth}
		buf := make([]byte, len(data))
		for _, mode := range []string{"helpers", "serial", "helpers", "serial"} {
			if mode == "serial" {
				for range cap(blockDecodeHelpers) {
					blockDecodeHelpers <- struct{}{}
				}
			}
			var lat []time.Duration
			for range n {
				t0 := time.Now()
				c := s.newAuthCtx()
				b, _, err := c.body(sha, int64(len(data)), 0)
				mustOK(t, err)
				if _, err := b.ReadAt(buf, 0); err != nil && err != io.EOF {
					t.Fatal(err)
				}
				lat = append(lat, time.Since(t0))
				row["programs"], row["program_bytes"] = c.st.progs.Load(), c.st.progBytes.Load()
				if !bytes.Equal(buf, data) {
					t.Fatalf("%s: replay differs", f)
				}
			}
			if mode == "serial" {
				for range cap(blockDecodeHelpers) {
					<-blockDecodeHelpers
				}
			}
			slices.Sort(lat)
			row[mode+"_ms"] = float64(lat[len(lat)/2].Microseconds()) / 1000
		}
		b, _ := json.Marshal(row)
		t.Log(string(b))
		if out := os.Getenv("DF29_OUT"); out != "" {
			if w, err := os.OpenFile(out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
				w.Write(append(b, '\n'))
				w.Close()
			}
		}
	}
}
