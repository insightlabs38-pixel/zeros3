//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA44SignedBodyRecords(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%t", grouped), func(t *testing.T) {
			if grouped {
				b9Grouped(t, 8<<10)
			} else {
				authLegacyLayout(t)
			}
			v0, v1 := df25Reloc(41, 1<<20)
			v2 := append([]byte(nil), v1...)
			for i := 1000; i < len(v2); i += 9973 {
				v2[i] ^= 0x5a
			}
			l := newAuthLab(t)
			rows := []df0Object{{key: "v0", raw: v0}, {key: "v1", raw: v1}, {key: "v2", raw: v2}}
			for _, r := range rows {
				l.put(r.key, r.raw)
			}
			p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
			p.noLZRCFrames = true
			rep := l.optimize(p)
			if rep.Failed != 0 || rep.Applied == 0 {
				t.Fatalf("body setup: %+v", rep)
			}
			l.offline(func() {})
			all, e := l.s.authFiles()
			if e != nil || len(all) == 0 {
				t.Fatalf("committed records: %v", e)
			}
			for _, r := range rows {
				h := sha256.Sum256(r.raw)
				rec, e := l.s.authLoad(h)
				if e != nil {
					t.Fatal(e)
				}
				if rec == nil || rec.Form != authFormDelta {
					continue
				}
				m := df0SignedRun(t, l, r, df0Queries(len(r.raw), 24, 441017), 2, false)
				m["grouped"] = grouped
				m["object"] = fmt.Sprintf("%x", h)
				df0Log(t, "MA44SIGNED", m)
				l.verifyOK("MA44 signed and reopened")
				return
			}
			t.Fatal("expected an ordinary native delta body")
		})
	}
}
