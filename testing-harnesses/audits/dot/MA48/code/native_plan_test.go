package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func ma48PlanLab(t testing.TB) (*authLab, []string) {
	t.Helper()
	d, e := os.ReadFile(filepath.Join(os.Getenv("MA48_FIXTURES"), "lua.tar"))
	if e != nil {
		t.Fatal(e)
	}
	l := newAuthLab(t)
	var hashes []string
	const width = 65536
	for rev := 0; rev < 6; rev++ {
		var out bytes.Buffer
		tw := tar.NewWriter(&out)
		// Reorder authentic payload entries and edit one independently. The
		// payload is public source material, but the tar files are deterministic fixtures.
		for k := 0; k < 8; k++ {
			j := (k + rev) % 8
			block := d[j*width : (j+1)*width]
			if j == 7 {
				block = append([]byte(nil), block...)
				block[337+rev] ^= byte(10 + rev)
			}
			if e := tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("native-%02d.txt", j), Mode: 0600, Size: int64(len(block)), Format: tar.FormatUSTAR}); e != nil {
				t.Fatal(e)
			}
			if _, e = tw.Write(block); e != nil {
				t.Fatal(e)
			}
		}
		if e := tw.Close(); e != nil {
			t.Fatal(e)
		}
		b := append([]byte(nil), out.Bytes()...)
		if kind, ok := repCandidate(bytes.NewReader(b), int64(len(b))); !ok || kind != repKindConcat {
			t.Fatalf("tar fixture is not natively eligible: %v %t", kind, ok)
		}
		h := sha256.Sum256(b)
		hashes = append(hashes, hex.EncodeToString(h[:]))
		l.put(fmt.Sprintf("rev/%02d.tar", rev), b)
	}
	return l, hashes
}
func ma48Policy(h []string, shape string, price bool) AuthPolicy {
	p := AuthPolicy{AllowRep: true, NoReadCost: true, Order: "oldest", Strategy: "forced", MinSaving: .03, PriceCurrentStorage: price}
	if shape != "off" {
		p.RepSkipIfDeltaAtMost = 0.97
		p.cache = newAuthPlanCache()
	}
	if shape == "skip" {
		for _, v := range h {
			k, _ := decodeHexSHA256(v)
			p.cache.deltaAdd[k] = 1
		}
	}
	return p
}
func TestMA48NativePlannerCosts(t *testing.T) {
	g1CDCSpecific(t, "hook")
	l, h := ma48PlanLab(t)
	for _, price := range []bool{false, true} {
		for _, shape := range []string{"off", "no-ratio", "skip"} {
			p := ma48Policy(h, shape, price)
			r, e := l.s.AuthorityMigrateContext(context.Background(), p)
			if e != nil || len(r.Plans) != len(h) {
				t.Fatalf("plan %s price=%t report=%+v err=%v", shape, price, r, e)
			}
			group, kept := 0, 0
			for _, v := range r.Plans {
				if v.Group != nil && !v.Group.Abandoned {
					group++
				}
				if v.Form == "cdc" {
					kept++
				}
			}
			if shape == "skip" {
				if r.RepNotBuilt != len(h) || kept != len(h) || group != 0 {
					t.Fatalf("skip path not taken %+v", r)
				}
			} else if group == 0 {
				t.Fatalf("native tar group did not finish %+v", r)
			}
			raw, e := json.Marshal(r.Plans)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("MA48NATIVE price=%t mode=%s plans=%d built_groups=%d cdc=%d skipped=%d plan_sha=%x", price, shape, len(r.Plans), group, kept, r.RepNotBuilt, sha256.Sum256(raw))
		}
	}
}
func BenchmarkMA48NativePlanner(b *testing.B) {
	l, h := ma48PlanLab(b)
	for _, shape := range []string{"off", "no-ratio", "skip"} {
		b.Run(shape, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				p := ma48Policy(h, shape, true)
				r, e := l.s.AuthorityMigrateContext(context.Background(), p)
				if e != nil || len(r.Plans) != len(h) {
					b.Fatal(e)
				}
			}
		})
	}
}
