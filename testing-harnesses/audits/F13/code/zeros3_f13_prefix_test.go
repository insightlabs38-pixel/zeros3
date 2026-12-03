package main

// F13 pilot P1: how many compressed bytes does a reader need to decode a
// plaintext prefix of an LZRC cold block, and what do larger blocks cost and
// save once a reader fetches and decodes only that prefix?
//
// Uses the engine's own encoder (newLZRCEncoder().encodeBlock, setDict,
// trainPackDict, decodeNativeDict, lzrcWorthTrying) and a generated verbatim
// copy of lzrcDecode with a per-symbol hook (zeros3_f13_trace_gen_test.go).
// Every block is decoded in full and compared with its input; sampled prefix
// decodes run on the truncated stream and are compared with the input prefix.
//
//	F13_INPUTS=dir F13_OUT=out.jsonl go test -run TestF13PrefixFrontier -count=1 -timeout 2h
//	optional: F13_BLOCKS=16,32,64,128,256,1024 (KiB)  F13_MODES=none,self
//	F13_LAYOUT=fixed (default: one record per object, fixed blocks) or cdc
//	(one record per engine CDC chunk, findCDCBoundary; blocks inside records,
//	and the codec-6 1/16 rule per record: a record that misses it is raw).

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const f13Step = 1 << 10 // need[] granularity: one entry per KiB of plaintext

type f13Block struct {
	File   string `json:"f"`
	Mode   string `json:"m"`
	B      int    `json:"B"`
	I      int    `json:"i"`
	R      int    `json:"r,omitempty"` // record (CDC chunk) index in layout=cdc
	Raw    int    `json:"raw"`
	Stored int    `json:"st"`
	RawBlk bool   `json:"rb,omitempty"`
	RawRec bool   `json:"rr,omitempty"`   // whole record raw (codec 0): read index covers it with raw pages
	Need   []int  `json:"need,omitempty"` // need[k]: stream bytes read when plaintext [0, k KiB) is produced
}

type f13Config struct {
	File       string  `json:"f"`
	Mode       string  `json:"m"`
	B          int     `json:"B"`
	Layout     string  `json:"layout"`
	Records    int     `json:"records"`
	RawRecords int     `json:"raw_records"`
	Logical    int     `json:"logical"`
	Blocks     int     `json:"blocks"`
	Stored     int     `json:"stored"`
	RawBlocks  int     `json:"raw_blocks"`
	DictBytes  int     `json:"dict_bytes"`
	DictStored int     `json:"dict_stored"`
	EncodeS    float64 `json:"encode_s"`
	DecodeS    float64 `json:"decode_s"` // plain lzrcDecode of every coded block, untraced
	Prefixes   int     `json:"prefix_checks"`
	SHA256     string  `json:"sha256"`
}

func f13Env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func TestF13PrefixFrontier(t *testing.T) {
	inDir, outPath := os.Getenv("F13_INPUTS"), os.Getenv("F13_OUT")
	if inDir == "" || outPath == "" {
		t.Skip("set F13_INPUTS and F13_OUT")
	}
	var sizes []int
	for _, s := range strings.Split(f13Env("F13_BLOCKS", "16,32,64,128,256,1024"), ",") {
		k, err := strconv.Atoi(s)
		if err != nil {
			t.Fatal(err)
		}
		sizes = append(sizes, k<<10)
	}
	modes := strings.Split(f13Env("F13_MODES", "none,self"), ",")
	ents, err := os.ReadDir(inDir)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range ents {
		if e.Type().IsRegular() {
			files = append(files, e.Name())
		}
	}
	slices.Sort(files)
	out, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	var mu sync.Mutex
	enc := json.NewEncoder(out)
	emit := func(v any) {
		mu.Lock()
		defer mu.Unlock()
		if err := enc.Encode(v); err != nil {
			t.Error(err)
		}
	}
	type job struct {
		file, mode string
		b          int
	}
	var jobs []job
	for _, f := range files {
		for _, m := range modes {
			for _, b := range sizes {
				jobs = append(jobs, job{f, m, b})
			}
		}
	}
	work := make(chan job)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range work {
				if err := f13Run(filepath.Join(inDir, j.file), j.file, j.mode, j.b, emit); err != nil {
					t.Errorf("%s %s %d: %v", j.file, j.mode, j.b, err)
				}
			}
		}()
	}
	for _, j := range jobs {
		work <- j
	}
	close(work)
	wg.Wait()
}

func f13Run(path, name, mode string, B int, emit func(any)) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	cfg := f13Config{File: name, Mode: mode, B: B, Logical: len(data), SHA256: fmt.Sprintf("%x", sum)}
	layout := f13Env("F13_LAYOUT", "fixed")
	cfg.Layout = layout
	var recs [][]byte
	switch layout {
	case "fixed":
		recs = [][]byte{data}
	case "cdc":
		for o := 0; o < len(data); {
			n := findCDCBoundary(data[o:], true)
			recs = append(recs, data[o:o+n])
			o += n
		}
	default:
		return fmt.Errorf("layout %q", layout)
	}
	cfg.Records = len(recs)
	var dict []byte
	var dm *lzrcModel
	if mode == "self" {
		// The engine trains a pack dictionary from up to packDictRecords records;
		// here the records are the CDC chunks (layout=cdc) or the object's own
		// 64 KiB slices (layout=fixed).
		var drecs [][]byte
		if layout == "cdc" {
			drecs = recs
		} else {
			for o := 0; o < len(data); o += 64 << 10 {
				drecs = append(drecs, data[o:min(len(data), o+64<<10)])
			}
		}
		if len(drecs) > packDictRecords {
			thin := make([][]byte, packDictRecords)
			for i := range thin {
				thin[i] = drecs[i*len(drecs)/packDictRecords]
			}
			drecs = thin
		}
		if d := trainPackDict(drecs); d != nil {
			stream, ok := newLZRCEncoder().encodeBlock(nil, d, len(d)-1)
			if ok {
				r, err := decodeNativeDict(stream, uint32(len(d)), sha256.Sum256(d))
				if err != nil {
					return err
				}
				dict, dm = d, r.value.model
				cfg.DictBytes, cfg.DictStored = len(d), len(stream)
			}
		}
	} else if mode != "none" {
		return fmt.Errorf("mode %q", mode)
	}
	e := newLZRCEncoder()
	e.setDict(dict, dm)
	type coded struct {
		blk, enc []byte
		rec      int
		rawRec   bool
	}
	var codedBlocks []coded
	t0 := time.Now()
	for r, rec := range recs {
		n := (len(rec) + B - 1) / B
		cfg.Blocks += n
		tbl := packBlockHeader + n*packBlockEntry // codec-6 table (packBlockMaxLog caps real B at 128 KiB)
		total := tbl
		var cb []coded
		for i := range n {
			blk := rec[i*B : min(len(rec), (i+1)*B)]
			var c []byte
			ok := false
			if lzrcWorthTrying(blk) {
				c, ok = e.encodeBlock(nil, blk, len(blk)-1)
				c = bytes.Clone(c)
			}
			if !ok {
				c = nil
				total += len(blk)
			} else {
				total += len(c)
			}
			cb = append(cb, coded{blk: blk, enc: c, rec: r})
		}
		if layout == "cdc" && total > len(rec)-max(1, len(rec)/16) {
			// encodeNative's rule: the record is stored raw (no table).
			cfg.RawRecords++
			for i := range cb {
				cb[i].enc, cb[i].rawRec = nil, true
			}
		} else {
			cfg.Stored += tbl
		}
		codedBlocks = append(codedBlocks, cb...)
	}
	cfg.EncodeS = time.Since(t0).Seconds()
	rng := rand.New(rand.NewPCG(uint64(B), uint64(len(data))))
	fresh := func() *lzrcModel {
		m := new(lzrcModel)
		if dm != nil {
			*m = *dm
		} else {
			m.reset()
		}
		return m
	}
	for i, cb := range codedBlocks {
		rec := f13Block{File: name, Mode: mode, B: B, I: i, R: cb.rec, Raw: len(cb.blk)}
		if cb.enc == nil {
			rec.Stored, rec.RawBlk, rec.RawRec = len(cb.blk), true, cb.rawRec
			cfg.RawBlocks++
			cfg.Stored += len(cb.blk)
			emit(rec)
			continue
		}
		rec.Stored = len(cb.enc)
		cfg.Stored += len(cb.enc)
		steps := (len(cb.blk) + f13Step - 1) / f13Step
		need := make([]int, steps+1)
		for k := range need {
			need[k] = -1
		}
		win := make([]byte, len(dict)+len(cb.blk))
		copy(win, dict)
		hook := func(pos, in int) {
			p := pos - len(dict)
			for k := p / f13Step; k >= 0 && need[k] < 0; k-- {
				need[k] = min(in, len(cb.enc))
			}
		}
		if err := f13TraceDecode(win, len(dict), cb.enc, fresh(), len(win)+1, hook); err != nil {
			return fmt.Errorf("block %d: traced decode: %w", i, err)
		}
		if !bytes.Equal(win[len(dict):], cb.blk) {
			return fmt.Errorf("block %d: traced decode differs", i)
		}
		for k := range need {
			if need[k] < 0 {
				need[k] = len(cb.enc)
			}
		}
		need[0] = 0
		// Prefix sufficiency: decode only need[k] stream bytes, stop at k KiB.
		checks := []int{steps / 4, steps / 2, 3 * steps / 4, 1 + rng.IntN(steps)}
		for _, k := range checks {
			if k <= 0 || k > steps {
				continue
			}
			L := min(k*f13Step, len(cb.blk))
			src := cb.enc[:min(len(cb.enc), max(need[k], 4))]
			w2 := make([]byte, len(dict)+len(cb.blk))
			copy(w2, dict)
			if err := f13TraceDecode(w2, len(dict), src, fresh(), len(dict)+L, nil); err != nil {
				return fmt.Errorf("block %d: prefix %d KiB from %d B: %w", i, k, need[k], err)
			}
			if !bytes.Equal(w2[len(dict):len(dict)+L], cb.blk[:L]) {
				return fmt.Errorf("block %d: prefix %d KiB from %d B differs", i, k, need[k])
			}
			cfg.Prefixes++
		}
		rec.Need = need
		emit(rec)
	}
	// Untraced engine decode throughput (single goroutine, shared host).
	t1 := time.Now()
	for _, cb := range codedBlocks {
		if cb.enc == nil {
			continue
		}
		win := make([]byte, len(dict)+len(cb.blk))
		copy(win, dict)
		if err := lzrcDecode(win, len(dict), cb.enc, fresh()); err != nil {
			return err
		}
	}
	cfg.DecodeS = time.Since(t1).Seconds()
	emit(cfg)
	return nil
}
