package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

type ma3279Case struct {
	Name, Dir string
	Live      []string
	Delta     bool
}

func TestMA3279CreateFixture(t *testing.T) {
	d := os.Getenv("MA3279_ROOT")
	if d == "" {
		t.Skip("fixture destination missing")
	}
	flat := ma3279Case{Name: "4096-tiny-pins", Dir: filepath.Join(d, "pins")}
	mustOK(t, os.MkdirAll(flat.Dir, 0700))
	s, e := OpenStore(flat.Dir)
	mustOK(t, e)
	for i := range 4096 {
		x := []byte(fmt.Sprintf("fixed complete independent body %08d", i))
		sum := sha256.Sum256(x)
		refs, e := s.authWritePieces(context.Background(), x)
		mustOK(t, e)
		mustOK(t, s.authPublish(&authRecord{SHA: sum, Gen: 1, Size: int64(len(x)), Form: authFormPin, Pieces: refs}))
		flat.Live = append(flat.Live, hex.EncodeToString(sum[:]))
	}
	mustOK(t, s.Close())
	l := authHistoryLab(t, 3279, 8, 900_000)
	l.migrate(AuthPolicy{MinSaving: .02, MaxDepth: 4, MaxBases: 2, AllowDelta: true, Order: "oldest"})
	l.reclaim()
	deep := ma3279Case{Name: "actual-delta-history", Dir: l.dir, Live: df87Scan(t, l.s).AuthLive, Delta: true}
	l.close()
	// authHistoryLab's temporary directory is removed when this test ends.
	// Copy the already closed, fully durable shape before measuring.
	target := filepath.Join(d, "delta")
	mustOK(t, os.CopyFS(target, os.DirFS(deep.Dir)))
	deep.Dir = target
	blob, e := json.Marshal([]ma3279Case{flat, deep})
	mustOK(t, e)
	mustOK(t, os.WriteFile(filepath.Join(d, "cases.json"), blob, 0600))
}

func TestMA3279AppliedProofPhase(t *testing.T) {
	d := os.Getenv("MA3279_ROOT")
	if d == "" {
		t.Skip("fixture missing")
	}
	casesJSON, e := os.ReadFile(filepath.Join(d, "cases.json"))
	mustOK(t, e)
	var cases []ma3279Case
	mustOK(t, json.Unmarshal(casesJSON, &cases))
	t.Setenv("ZEROS3_MAINT_WORKERS", "4")
	rounds, e := strconv.Atoi(os.Getenv("MA3279_ROUND"))
	mustOK(t, e)
	arm := os.Getenv("MA3279_ARM")
	for _, c := range cases {
		s, e := OpenStore(c.Dir)
		mustOK(t, e)
		// Check migrated fixtures actually contain dependencies without
		// preheating the measured store's in-process metadata cache.
		if c.Delta {
			n := 0
			for _, v := range c.Live {
				sha, e := decodeHexSHA256(v)
				mustOK(t, e)
				rec, e := s.authLoad(sha)
				mustOK(t, e)
				if rec == nil {
					t.Fatal("missing live body")
				}
				if len(rec.Bases) > 0 {
					n++
				}
			}
			if n < 2 {
				t.Fatal("not a real dependency holdout")
			}
			mustOK(t, s.Close())
			s, e = OpenStore(c.Dir)
			mustOK(t, e)
		}
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		var res VerifyResult
		s.verifyBodiesDeep(reachabilityResult{AuthLive: c.Live}, &res)
		wall := time.Since(start)
		runtime.ReadMemStats(&after)
		mustOK(t, s.Close())
		if res.AuthoritiesVerified != len(c.Live) || len(res.Issues) != 0 {
			t.Fatalf("bad %s proofs: %d/%d %v", c.Name, res.AuthoritiesVerified, len(c.Live), res.Issues)
		}
		t.Logf("MA3279 exact corpus=%s round=%d arm=%s verified=%d fixture=%x wall=%d alloc=%d mallocs=%d",
			c.Name, rounds, arm, res.AuthoritiesVerified, sha256.Sum256([]byte(strings.Join(c.Live, "|"))), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
	}
}
