package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
)

type ma39FaultSink struct {
	unit int
	err  error
}

func (*ma39FaultSink) Plain([]byte) error { return nil }
func (s *ma39FaultSink) Unit(i int, _ []byte) error {
	if i != s.unit {
		return fmt.Errorf("sink order %d, want %d", i, s.unit)
	}
	if i == 1 {
		return s.err
	}
	s.unit++
	return nil
}

func TestMA39AutoAndSinkOrdering(t *testing.T) {
	raw := ma39Read(t, "lua.tar.gz")
	cfg := repIRStreamConfig{Workers: 1, Profile: repIRAutoProfile, Mode: "fast", ProbeFirst: 1, ProbeEvery: 128}
	a, x, _ := ma39Encode(t, raw, cfg, true)
	cfg.Workers = 3
	b, y, _ := ma39Encode(t, raw, cfg, true)
	if !bytes.Equal(a.Skeleton, b.Skeleton) || !bytes.Equal(a.RangeIndexData, b.RangeIndexData) || !bytes.Equal(x.plain, y.plain) || !slices.EqualFunc(x.units, y.units, bytes.Equal) {
		t.Fatal("automatic probe changed output between worker modes")
	}
	h, e := gzipHeaderLen(raw)
	if e != nil {
		t.Fatal(e)
	}
	stop := errors.New("test sink stopped after one unit")
	for _, workers := range []int{1, 3} {
		for _, p := range []uint8{7, repIRAutoProfile} {
			cfg.Workers = workers
			cfg.Profile = p
			sink := &ma39FaultSink{err: stop}
			_, _, e = repIREncodeStream(bytes.NewReader(raw[h:]), cfg, sink)
			if !errors.Is(e, stop) || sink.unit != 1 {
				t.Fatalf("encode error order w=%d p=%d unit=%d: %v", workers, p, sink.unit, e)
			}
		}
		attempts := 0
		e = repIRReconstructStream(io.Discard, a.Skeleton, func(i int) ([]byte, error) { return x.units[i], nil }, bytes.NewReader(x.plain), repIRStreamDecodeOptions{Workers: workers, Checkpoint: func() error {
			attempts++
			if attempts == 3 {
				return stop
			}
			return nil
		}})
		if !errors.Is(e, stop) || attempts != 3 {
			t.Fatalf("decode checkpoint w=%d checkpoints=%d: %v", workers, attempts, e)
		}
	}
}
