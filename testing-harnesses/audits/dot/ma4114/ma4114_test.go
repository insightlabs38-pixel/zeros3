package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func TestMA4114SignedModelWriter(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	plain := bytes.Repeat([]byte{0, 60, 1, 60, 2, 60, 3, 60}, 1<<16)
	base := repZ4ModelSafetensors(t, plain)
	l.put("base.safetensors", base)
	baseEntry, _ := l.manifest("base.safetensors")
	earlier := repMustRoot(t, l.s, baseEntry.manifestUUID)
	for i := 113; i < len(plain); i += 61439 {
		plain[i] ^= 7
	}
	target := repZ4ModelSafetensors(t, plain)
	l.put("target.safetensors", target)
	entry, _ := l.manifest("target.safetensors")
	root := repMustRoot(t, l.s, entry.manifestUUID)
	src := l.s.newRepSource(root.Descs, nil)
	env := &repEnv{Src: src, Limits: repProdLimits}
	c, e := env.open(root.Rep)
	mustOK(t, e)
	if c.Rep.Kind != repKindModel {
		t.Fatal("native model writer absent", c.Rep.Kind)
	}
	found := false
	for i, m := range c.Rep.Members {
		if m.Role != repDerived {
			continue
		}
		tc, e := c.child(i)
		mustOK(t, e)
		h, e := repModelHops(tc)
		mustOK(t, e)
		recipe, e := repMDparseModelRecipe(tc.Rep)
		mustOK(t, e)
		if h == 2 && len(recipe.Ops) == 1 && recipe.Ops[0].Tag == repMDopXORPlanes {
			found = true
		}
	}
	if !found {
		t.Fatal("model basis did not exercise actual residual-plane writer")
	}
	reachable, e := env.reachable(root.Rep)
	mustOK(t, e)
	if _, ok := reachable.Role[earlier.Rep]; ok {
		t.Fatal("retains whole earlier object")
	}
	src.close()
	l.exact("base plus dependent")
	mustOK(t, l.s.DeleteObject("b", "base.safetensors"))
	delete(l.want, "base.safetensors")
	l.offline(func() {
		zero := 0
		_, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: "base.safetensors", KeepLast: &zero}, true)
		mustOK(t, e)
		_, e = gcCollect(l.dir, true)
		mustOK(t, e)
		_, e = repackStore(l.dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 100, Compress: true})
		mustOK(t, e)
	})
	l.exact("retired base's tensor remains reachable")
	signed := gf2SignedReader(t, &authLab{t: t, dir: l.dir, s: l.s})
	if !bytes.Equal(signed("target.safetensors", 0, 0), target) {
		t.Fatal("signed whole differs")
	}
	for _, o := range []int{0, 4093, 65531, (256 << 10) - 3, 256 << 10, len(target) - 4096} {
		if !bytes.Equal(signed("target.safetensors", o, 4096), target[o:o+4096]) {
			t.Fatal("signed axis differs", o)
		}
	}
	t.Log("MA4114 exact: native basis, residual plane bytes, post-retirement signed ranges")
}

func TestMA4114ScratchBound(t *testing.T) {
	const readers = 8
	const n = (1 << 20) + 206
	ch := make(chan error, readers)
	for lane := range readers {
		go func(lane int) {
			raw := make([]byte, n)
			for i := range raw {
				raw[i] = byte((i*31 + lane*101) ^ i>>7)
			}
			p := &repModelPlaneReader{src: bytes.NewReader(raw), size: n, width: 2,
				elems: repModelWindow / 2, h: sha256.New()}
			h := sha256.New()
			if k, e := io.CopyBuffer(h, p, make([]byte, 2031+lane*2)); e != nil || k != n {
				ch <- fmt.Errorf("lane %d writer size=%d err=%v", lane, k, e)
				return
			}
			wantRaw := sha256.Sum256(raw)
			wantPlane := sha256.Sum256(repMDPlaneChunks(raw, 2, repModelWindow/2))
			if !bytes.Equal(p.h.Sum(nil), wantRaw[:]) || !bytes.Equal(h.Sum(nil), wantPlane[:]) {
				ch <- fmt.Errorf("lane %d scratch data aliased", lane)
				return
			}
			if cap(p.raw) > repModelWindow || cap(p.out) > repModelWindow {
				ch <- fmt.Errorf("lane %d exceeded raw/plane caps %d/%d", lane, cap(p.raw), cap(p.out))
				return
			}
			ch <- nil
		}(lane)
	}
	for range readers {
		mustOK(t, <-ch)
	}
	t.Log("MA4114 exact: eight independent writer lanes with two bounded windows each")
}
