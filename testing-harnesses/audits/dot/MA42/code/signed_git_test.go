//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA42SignedGit(t *testing.T) {
	for _, corp := range []string{"tiny256", "authentic"} {
		t.Run(corp, func(t *testing.T) {
			wire, _, _ := ma42Fixture(t, corp)
			l := newAuthLab(t)
			l.s.setRepMode(repModePrefer)
			obj := df0Object{key: corp + ".pack", raw: wire}
			l.put(obj.key, obj.raw)
			m := l.man(obj.key)
			root := repMustRoot(t, l.s, m.ManifestUUID)
			src := l.s.newRepSource(root.Descs, nil)
			call, err := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			src.close()
			if err != nil || call.Rep.Kind != repKindGit {
				t.Fatalf("native Git form was not admitted: %v", err)
			}
			rec := df0SignedRun(t, l, obj, df0Queries(len(wire), 24, 420611), 2, false)
			rec["digest"] = fmt.Sprintf("%x", sha256.Sum256(wire))
			df0Log(t, "MA42SIGNED", rec)
			l.verifyOK("MA42 signed Git roundtrip")
		})
	}
}
