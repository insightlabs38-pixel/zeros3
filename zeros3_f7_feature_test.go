package main

// Imported from the F7 audit (audit/df-f7-f14, testing-harnesses/audits/F7/code) as the F7-002 regression.

// F7 section C: feature floors. authRecordFeatures derives the xd3/xd2/zw2/zn7 markers of a delta record
// from casRead(rec.Pieces[0].SHA) and treats a read error as "no marker". This test makes the first piece
// unreadable only between authCheckClosure and the feature step (hookAuthBeforeFormat .. hookAuthAfterFormat),
// the window of a transient I/O error, then checks whether a version-3 record can become durable while
// FORMAT.json lacks "xd3" (the fence that makes a pre-DF25 build refuse the store).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestF7FeatureFloorTransientRead(t *testing.T) {
	v0, v1 := df25Reloc(41, 1<<20)
	_, v2 := df25Reloc(41, 1<<20)
	v2 = append([]byte(nil), v2...)
	for i := 1000; i < len(v2); i += 9973 {
		v2[i] ^= 0x5a
	}
	l := newAuthLab(t)
	l.put("v0", v0)
	l.put("v1", v1)
	l.put("v2", v2)
	var mu sync.Mutex
	hidden := map[string]string{}
	hides := 0
	prev := testHook
	t.Cleanup(func() { testHook = prev })
	testHook = func(p string) {
		mu.Lock()
		defer mu.Unlock()
		switch p {
		case hookAuthBeforeFormat:
			_ = filepath.WalkDir(filepath.Join(l.dir, "chunks"), func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || strings.HasSuffix(path, ".f7hide") {
					return nil
				}
				f, err := os.Open(path)
				if err != nil {
					return nil
				}
				var h [5]byte
				n, _ := f.Read(h[:])
				f.Close()
				if n == 5 && string(h[:4]) == xdMagic && h[4] >= xdVersionExt {
					if os.Rename(path, path+".f7hide") == nil {
						hidden[path] = path + ".f7hide"
						hides++
					}
				}
				return nil
			})
		case hookAuthAfterFormat:
			for p, q := range hidden {
				_ = os.Rename(q, p)
			}
			clear(hidden)
		}
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
	rep, oerr := l.s.AuthorityOptimize(context.Background(), b6Policy(pol))
	testHook = prev
	vers := df25StoreVersions(t, l)
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	var f storeFormat
	mustOK(t, json.Unmarshal(raw, &f))
	up, err := l.s.authorityFeatureUpgrade(false)
	mustOK(t, err)
	hasXD3 := bytes.Contains(raw, []byte(`"xd3"`))
	row := map[string]any{"test": "F7FeatureFloorTransientRead", "applied": rep.Applied, "failed": rep.Failed, "optimize_err": fmt.Sprint(oerr),
		"hidden_first_pieces": hides, "versions": vers, "format_features": f.Features, "format_has_xd3": hasXD3,
		"upgrade_required": up.Required, "upgrade_missing": up.Missing}
	f7Emit(t, row)
	l.exact("after transient-read publish")
	if vers[xdVersionResid] > 0 && !hasXD3 {
		t.Errorf("F7: %d version-3 delta record(s) durable while FORMAT.json lacks xd3 (fence fail-open); `authority features` reports missing %v", vers[xdVersionResid], up.Missing)
	}
	if vers[xdVersionExt] > 0 && !bytes.Contains(raw, []byte(`"xd2"`)) {
		t.Errorf("F7: %d version-2 delta record(s) durable while FORMAT.json lacks xd2", vers[xdVersionExt])
	}
	// The read error is transient: a later run (no fault) must reach the same end state with the fence raised.
	rep2, err := l.s.AuthorityOptimize(context.Background(), b6Policy(pol))
	mustOK(t, err)
	vers2 := df25StoreVersions(t, l)
	raw2, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	f7Emit(t, map[string]any{"test": "F7FeatureFloorTransientRead/retry", "applied": rep2.Applied, "failed": rep2.Failed,
		"versions": vers2, "format_has_xd3": bytes.Contains(raw2, []byte(`"xd3"`))})
	l.exact("after retry")
	if vers2[xdVersionResid] > 0 && !bytes.Contains(raw2, []byte(`"xd3"`)) {
		t.Errorf("F7: after a fault-free retry, version-3 records still lack the xd3 fence")
	}
}

func f7Emit(t *testing.T, kv map[string]any) {
	b, _ := json.Marshal(kv)
	t.Logf("F7JSON %s", b)
}
