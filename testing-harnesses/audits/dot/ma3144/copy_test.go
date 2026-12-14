package main

import (
	"bytes"
	"testing"
)

func TestMA3144WholeSourceBuffer(t *testing.T) {
	g1CDCSpecific(t, "hook")
	defer func() { ma3144Enabled.Store(false) }()
	exact := 0
	for _, shape := range []string{"xd", "windowed", "plain"} {
		t.Run(shape, func(t *testing.T) {
			ma3144Enabled.Store(false)
			var l *authLab
			switch shape {
			case "xd":
				l = df42Lab(t)
			case "windowed":
				l = df42WindowedLab(t)
			default:
				l = newAuthLab(t)
				l.put("v0", b5Text(3144, 660<<10))
			}
			var directSeen int64
			for _, key := range []string{"base", "v0", "v1", "v2"} {
				want, ok := l.want[key]
				if !ok {
					continue
				}
				for _, arm := range []bool{false, true} {
					ma3144Enabled.Store(arm)
					ma3144Direct.Store(0)
					ma3144Copies.Store(0)
					got, e := l.s.manifestBytes(l.man(key))
					mustOK(t, e)
					if !bytes.Equal(got, want) {
						t.Fatal("whole authoritative output changed", shape, key)
					}
					direct, copied := ma3144Direct.Load(), ma3144Copies.Load()
					if direct+copied != int64(len(want)) || (!arm || shape == "plain") && direct != 0 {
						t.Fatal("copy path or accounting mismatch", shape, key, arm, direct, copied)
					}
					directSeen += direct
					t.Logf("MA3144_LANE form=%s key=%s candidate=%v direct=%d copied=%d", shape, key, arm, direct, copied)
					exact++
				}
			}
			if shape != "plain" && directSeen == 0 {
				t.Fatal("fixture did not use the authoritative direct output")
			}
		})
	}
	t.Logf("MA3144 exact whole-source materializations=%d", exact)
}
