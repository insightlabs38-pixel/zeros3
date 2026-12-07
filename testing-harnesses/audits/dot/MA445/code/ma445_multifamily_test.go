package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"testing"
	"time"
)

func TestMA445MixedHeldHistory(t *testing.T) {
	root, zroot := os.Getenv("LR222_INPUT"), os.Getenv("LR236_INPUT")
	if root == "" || zroot == "" {
		t.Fatal("set LR222_INPUT and LR236_INPUT")
	}
	inputs := []struct{ family, root, a, b, ha, hb string }{
		{"lua", root, "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", root, "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
		{"zlib", zroot, "zlib-1.3.2.tar.gz", "zlib-1.4.tar.gz", "bb329a0a2cd0274d05519d61c667c062e06990d72e125ee2dfa8de64f0119d16", "02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584"},
	}
	type history struct {
		orig, new   []byte
		oldManifest manifestV1
	}
	hist := make([]history, len(inputs))
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	for i, x := range inputs {
		h := &hist[i]
		h.orig = lr222Read(t, x.root, x.a, x.ha)
		h.new = lr222Read(t, x.root, x.b, x.hb)
		l.put(x.family, h.orig)
		h.oldManifest = l.man(x.family)
	}
	// Interleaving makes each same-key newest release compete with temporal
	// neighbours and sketch proposals from unrelated histories.
	for i := range len(inputs) {
		idx := len(inputs) - 1 - i
		l.put(inputs[idx].family, hist[idx].new)
	}
	mustOK(t, l.s.ensureFeature(agFeature))
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true, CompiledTransforms: true, PackSmall: true, SurvivorWeight: 1, noPlanCache: true}
	report, e := l.s.AuthorityOptimize(ctx, p)
	mustOK(t, e)
	if report.Failed != 0 {
		t.Fatal(report.Changes)
	}
	noBaseEvicted := map[string]int{}
	measure := func(stage string) {
		_, e := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
		mustOK(t, e)
		l.close()
		l.open()
		l.exact(stage)
		l.verifyOK(stage)
		for i, x := range inputs {
			h := &hist[i]
			n := 0
			for _, c := range h.oldManifest.Chunks {
				sha, e := decodeHexSHA256(c.SHA256)
				mustOK(t, e)
				if k, e := l.s.casStat(sha); e == nil && k == c.Length {
					n++
				}
			}
			noBaseEvicted[x.family] = n
			if stage == "retained" {
				got := repReadAll(t, l.s, h.oldManifest, byteRange{0, int64(len(h.orig)) - 1})
				if !bytes.Equal(got, h.orig) {
					t.Fatal("lost historical bytes", x.family)
				}
			}
			if r, e := l.s.authLoad(sha256.Sum256(h.new)); e != nil || r != nil {
				t.Fatal("newest unexpectedly non-CDC", x.family, r, e)
			}
		}
		total, pack, _ := fb13Allocation(t, l.dir)
		df0Log(t, "MA445_MIXED", map[string]any{"stage": stage, "total": total, "pack": pack, "old_cdc_kept": noBaseEvicted, "options": report.Options, "changes": report.Changes, "encodes": report.Encodes, "enc_s": report.EncodeSeconds, "opt_s": report.Seconds})
	}
	measure("retained")
	l.offline(func() {
		r, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, e)
		if r.VersionsPruned != len(inputs) {
			t.Fatal(r)
		}
	})
	measure("pruned")
}
