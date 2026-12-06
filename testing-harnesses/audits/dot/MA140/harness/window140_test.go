package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
)

func TestMA140WindowGeometry(t *testing.T) {
	variant := os.Getenv("ZS_MA140_VARIANT")
	if variant == "" {
		t.Skip("set ZS_MA140_VARIANT=base|count|byte")
	}
	const width, n = 192 << 10, 65
	spec := stagedFixture139{n: width, shape: "compress"}
	batch, ids := spec.batch(n)
	for _, policy := range []string{"none", "fixed", "adaptive"} {
		t.Run(policy, func(t *testing.T) {
			s := Store{}
			if policy != "none" {
				s.backgroundYield = policy
			}
			b := open139(t)
			var charge []int
			read := func(hash [32]byte) ([]byte, error) { return spec.row(ids[hash]), nil }
			pause := func(count int64) error { charge = append(charge, int(count/width)); return nil }
			err := s.stageRecordsParallel(b, batch, read, func(_ compactCandidate, e error) error { return e }, newPackCompressor(), 2, pause)
			mustOK(t, err)
			limit := 42
			if policy == "adaptive" && variant == "count" {
				limit = 16
			}
			if policy == "adaptive" && variant == "byte" {
				limit = 10
			}
			expected := 0
			for left := n; left > 0; left -= limit {
				expected++
			}
			if len(charge) != expected {
				t.Fatal("window limit wrong", limit, charge)
			}
			spent := 0
			for _, c := range charge {
				if c != min(limit, n-spent) {
					t.Fatal("bad window", c, spent, limit)
				}
				spent += c
			}
			if spent != n || b.Records() != n {
				t.Fatal("lost records", spent, b.Records())
			}
			path, _, err := b.Finish()
			mustOK(t, err)
			id := 0
			pack, _, e := verifyPackFileWhile(path, func(e packEntry, data, _ []byte) bool {
				if id >= len(batch) || e.sha != batch[id].sum || sha256.Sum256(data) != e.sha {
					t.Fatal("ordered record changed", id)
				}
				id++
				return true
			})
			mustOK(t, e)
			if id != n {
				t.Fatal("verification lost record", id)
			}
			fmt.Printf("WINDOW140\t%s\t%d\t%s\n", policy, len(charge), pack.id)
		})
	}
}

func TestMA140AdaptiveCancellation(t *testing.T) {
	v := os.Getenv("ZS_MA140_VARIANT")
	if v == "" {
		t.Skip("set ZS_MA140_VARIANT=base|count|byte")
	}
	max := 64
	if v != "base" {
		max = 16
	}
	spec := stagedFixture139{n: 64 << 10, shape: "compress"}
	batch, ids := spec.batch(130)
	store := Store{backgroundYield: "adaptive"}
	b := open139(t)
	stop := errors.New("MA140 checkpoint cancellation fixture")
	var records atomic.Int64
	err := store.stageRecordsParallel(b, batch, func(hash [32]byte) ([]byte, error) {
		records.Add(1)
		return spec.row(ids[hash]), nil
	}, func(_ compactCandidate, e error) error { return e }, newPackCompressor(), 2, func(charged int64) error {
		if charged != int64(max*(64<<10)) {
			t.Fatalf("first pause byte charge %d", charged)
		}
		return stop
	})
	if !errors.Is(err, stop) || records.Load() != int64(max) || b.Records() != 0 {
		t.Fatal("canceled staged work escaped", err, records.Load(), b.Records())
	}
}
