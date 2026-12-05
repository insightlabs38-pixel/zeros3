package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA47PublishedBaseProof(t *testing.T) {
	g1CDCSpecific(t, "hook")
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%t", grouped), func(t *testing.T) {
			if grouped {
				b9Grouped(t, 8<<10)
			} else {
				authLegacyLayout(t)
			}
			l, rec, pins, want := ma47ProofLab(t, 175109)
			for _, p := range pins {
				if e := l.s.authPublish(p); e != nil {
					t.Fatal(e)
				}
			}
			l.offline(func() {})
			for sum := range pins {
				loc, known, e := l.s.agLookup(sum)
				if e != nil || known != grouped || grouped && loc.kind != agRecordFrame {
					t.Fatalf("unexpected pinned base layout grouped=%t known=%t: %v", grouped, known, e)
				}
				b, e := l.s.authLoad(sum)
				if e != nil || b == nil || b.Form != authFormPin {
					t.Fatal("reopen published base", e)
				}
			}
			var out bytes.Buffer
			whole, pr, e := l.s.authProveWithOutput(context.Background(), rec, nil, 17, &out)
			if e != nil || !bytes.Equal(out.Bytes(), want) {
				t.Fatalf("published base proof: %v", e)
			}
			t.Logf("MA47PUBLISHED grouped=%t whole=%d cold_probe=%.9f sha=%x", grouped, whole, pr, sha256.Sum256(out.Bytes()))
		})
	}
}
