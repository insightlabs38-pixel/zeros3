package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func TestMA457MatchModel(t *testing.T) {
	ma455Each(func(family string, level int) {
		t.Run(fmt.Sprintf("%s/%d", family, level), func(t *testing.T) {
			p, _, _ := ma455Corpus(t, family, level)
			var plain, units, again bytes.Buffer
			r, e := repZSParse(bytes.NewReader(p), &plain, &units, repZSOptions{CheckpointEvery: 3})
			if e != nil {
				t.Fatal(e)
			}
			model := 0
			for _, f := range r.Skeleton.Frames {
				for _, x := range f.Blocks {
					if x.Model {
						model++
					}
				}
			}
			if model == 0 || len(r.Checkpoints) == 0 {
				t.Fatal("no model/checkpoint coverage")
			}
			sum := sha256.Sum256(units.Bytes())
			if _, e = repZSReplay(&again, r.Raw, &units, &plain, repZSLimits{}); e != nil || !bytes.Equal(again.Bytes(), p) {
				t.Fatalf("replay identity: %v", e)
			}
			t.Logf("MA457 %s/%d model=%d checkpoints=%d skeleton=%x units=%x", family, level, model, len(r.Checkpoints), sha256.Sum256(r.Raw), sum)
		})
	})
	// Exact first-mismatch offsets across word boundaries, including unequal lengths.
	p := bytes.Repeat([]byte{0xa5}, 129)
	for n := 0; n <= len(p); n++ {
		for i := 0; i <= n; i++ {
			q := append([]byte(nil), p[:n]...)
			if i < n {
				q[i] ^= 0x80
			}
			if v := repZSlce(p, q); v != i {
				t.Fatalf("LCE n=%d i=%d got %d", n, i, v)
			}
		}
	}
}

func BenchmarkMA457MatchModel(b *testing.B) {
	ma455Each(func(family string, level int) {
		p, _, _ := ma455Corpus(b, family, level)
		var plain, units bytes.Buffer
		r, e := repZSParse(bytes.NewReader(p), &plain, &units, repZSOptions{})
		if e != nil {
			b.Fatal(e)
		}
		plainBytes, unitBytes := plain.Bytes(), units.Bytes()
		b.Run(fmt.Sprintf("parse/%s/%d", family, level), func(b *testing.B) {
			b.SetBytes(int64(len(plainBytes)))
			for b.Loop() {
				if _, e := repZSParse(bytes.NewReader(p), io.Discard, nil, repZSOptions{}); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(fmt.Sprintf("replay/%s/%d", family, level), func(b *testing.B) {
			b.SetBytes(int64(len(plainBytes)))
			for b.Loop() {
				if _, e := repZSReplay(io.Discard, r.Raw, bytes.NewReader(unitBytes), bytes.NewReader(plainBytes), repZSLimits{}); e != nil {
					b.Fatal(e)
				}
			}
		})
	})
}
