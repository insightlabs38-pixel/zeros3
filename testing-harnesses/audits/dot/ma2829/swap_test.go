package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMA2829NoPhysicalRetirement(t *testing.T) {
	mode := os.Getenv("MA2829_MODE")
	if mode == "" {
		t.Skip("strict stock/no-empty comparison")
	}
	useLooseLayout(t, "deterministic seed pack with clean locator")
	for _, cancelled := range []bool{false, true} {
		name := "empty"
		if cancelled {
			name = "cancelled"
		}
		t.Run(name, func(t *testing.T) {
			lab := newAuthLab(t)
			body := genRandomBytes(588, 2<<20)
			lab.put("object", body)
			lab.close()
			_, e := compactStore(lab.dir, compactOptions{TargetBytes: 4 << 20, MinBytes: 1})
			mustOK(t, e)
			lab.open()
			defer lab.close()
			s := lab.s
			before := s.packSnap()
			if before.gone != nil || len(before.packs) != 1 || len(before.levels) != 1 {
				t.Fatalf("expected clean pack snapshot")
			}
			files := packFileSet(t, lab.dir)
			carry := &packCarry{}
			if cancelled {
				p := before.packs[0]
				carry.doomed = []packUsage{{idx: 0, tier: p.tier, Tier: p.tier.String(), ID: p.id, Size: p.size}}
				s.retire.add(p.tier, p.id, p.path, p.size)
				s.retire.cancel(p.tier, p.id)
			}
			var report MaintReport
			mustOK(t, s.maintSwap(&maintEpoch{}, carry, nil, nil, defaultMaintOptions(), &report))
			after := s.packSnap()
			// A metadata-only durability gate uses an allocated bitmap as dirty
			// even when all bits are zero. Write only into an isolated test path.
			err := writeLocatorGeneration(t.TempDir(), after, [32]byte{11})
			if mode == "no-empty" {
				if before != after || after.gone != nil || err != nil {
					t.Fatalf("no-op lost clean locator fast path: %v", err)
				}
			} else {
				if before == after || after.gone == nil || after.isGone(0) || err == nil || !strings.Contains(err.Error(), "requires a clean, fully indexed sealed inventory") {
					t.Fatalf("owner did not reproduce an all-zero retirement map: %v", err)
				}
			}
			if !reflect.DeepEqual(files, packFileSet(t, lab.dir)) {
				t.Fatal("pack files changed")
			}
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			srv, signer := newTestServerAndSignerFor(t, s)
			req, p, q := mustAuthTestRequest("GET", "/b/object", nil)
			req.Header.Set("Range", "bytes=975-5070")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			res := httptest.NewRecorder()
			srv.ServeHTTP(res, req)
			if res.Code != http.StatusPartialContent || !bytes.Equal(body[975:5071], res.Body.Bytes()) {
				t.Fatalf("signed range differs: %d", res.Code)
			}
			t.Logf("MA2829 mode=%s case=%s reused=%t eligible=%t signed=1", mode, name, before == after, err == nil)
		})
	}
}
