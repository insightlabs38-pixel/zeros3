package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
)

func TestMA288ParallelCarryDispatch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := df47Warm(t, df47TextObjects(180))
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	type data struct {
		sum           [32]byte
		plain, stored []byte
		codec         byte
	}
	var expected []data
	cc := &coldCarry{plain: make(map[[32]byte]coldCarryRec)}
	for _, p := range s.packSnap().packs {
		f, e := os.Open(p.path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		_, entries, e := loadPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		for _, x := range entries {
			if x.codec != packCodecDeflate || len(expected) >= 136 {
				continue
			}
			if _, exists := cc.plain[x.sha]; exists {
				continue
			}
			r := coldCarryRec{f: f, e: x}
			b, _, e := cc.readCarried(r)
			if e != nil {
				t.Fatal(e)
			}
			decoded, e := cc.decodeCarried(r, b, packDictValue{})
			if e != nil {
				t.Fatal(e)
			}
			expected = append(expected, data{x.sha, decoded, bytes.Clone(b), x.codec})
			cc.plain[x.sha] = r
		}
	}
	if len(expected) != 136 {
		t.Fatal("insufficient source records", len(expected))
	}
	var misses = map[[32]byte][]byte{}
	for i := range 13 {
		b := []byte(fmt.Sprintf("fallback unique record %d", i))
		h := sha256.Sum256(b)
		expected = append(expected, data{sum: h, plain: b})
		misses[h] = b
	}
	batch := make([]compactCandidate, len(expected))
	for i, d := range expected {
		batch[i] = compactCandidate{sum: d.sum, size: int64(len(d.plain))}
	}
	for _, handled := range []bool{false, true} {
		comp := newPackCompressor()
		comp.carry = cc
		b, e := s.newPackBuilder(tierWarm, comp, len(batch))
		if e != nil {
			t.Fatal(e)
		}
		defer b.Abort()
		var fileCalls, rawCalls atomic.Int64
		fallback := func(sum [32]byte) ([]byte, error) {
			d, ok := misses[sum]
			if !ok {
				return nil, fmt.Errorf("attempted fallback for carried digest %x", sum)
			}
			return d, nil
		}
		simple := func(sum [32]byte) ([]byte, error) { rawCalls.Add(1); return fallback(sum) }
		var handleReader stageSourceReader
		if handled {
			handleReader = func(sum [32]byte, h *packHandles) ([]byte, error) {
				if h == nil {
					return nil, fmt.Errorf("missing worker-local handle")
				}
				fileCalls.Add(1)
				return fallback(sum)
			}
		}
		before := cc.plainMoved.Load()
		e = s.stageRecordsParallelH(b, batch, simple, handleReader, func(_ compactCandidate, e error) error { return e }, comp, 4, nil)
		if e != nil || len(b.entries) != len(batch) || cc.plainMoved.Load()-before != 136 {
			t.Fatal("carry dispatch", handled, e, len(b.entries), cc.plainMoved.Load()-before)
		}
		if handled && (fileCalls.Load() != 13 || rawCalls.Load() != 0) || !handled && (rawCalls.Load() != 13 || fileCalls.Load() != 0) {
			t.Fatal("wrong fallback lane", handled, fileCalls.Load(), rawCalls.Load())
		}
		for i, x := range expected {
			d, e := b.readRecord(i)
			if e != nil || !bytes.Equal(d, x.plain) {
				t.Fatal("record proof", i, e)
			}
			if x.stored != nil {
				row := b.entries[i]
				payload := make([]byte, row.stored)
				if _, e = b.f.ReadAt(payload, int64(row.off)); e != nil || row.codec != x.codec || !bytes.Equal(payload, x.stored) {
					t.Fatal("carry payload", i, e)
				}
			}
		}
	}
}
