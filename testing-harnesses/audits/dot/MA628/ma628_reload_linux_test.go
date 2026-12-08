package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync/atomic"
	"testing"
	"time"
)

func lr302Vector() [13]int64 {
	p := [...]*atomic.Int64{&lr302ReloadCalls, &lr302OpenedIndexes, &lr302InventoryNanos, &lr302Before, &lr302After, &lr302MoveDirty, &lr302BeforeNanos, &lr302AfterNanos, &lr302CarryNanos, &lr302Final, &lr302FinalNanos, &lr302Skipped, &lr302Fixed}
	var v [13]int64
	for i, x := range p {
		v[i] = x.Load()
	}
	return v
}

func TestMA628ActualApply(t *testing.T) {
	seed := os.Getenv("LR302_SEED")
	if seed == "" {
		t.Skip("pinned MA627 loose-origin seed required")
	}
	useLooseLayout(t, "retain no hidden segment writes when creating whole-move packs")
	all := []string{"mixed", "moved-and-mixed", "compliant"}
	sizes := []int64{64 << 10, 256 << 10, 1024 << 10}
	if os.Getenv("MA627_REVERSE") == "1" {
		all[0], all[2] = all[2], all[0]
		sizes[0], sizes[2] = sizes[2], sizes[0]
	}
	for _, work := range all {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s/%d", work, size), func(t *testing.T) {
				dir := t.TempDir()
				mustOK(t, os.CopyFS(dir, os.DirFS(seed)))
				switch work {
				case "moved-and-mixed":
					s, e := OpenStore(dir)
					mustOK(t, e)
					for i := range 120 {
						mustPutObject(t, s, "site", fmt.Sprintf("cold/whole/%03d", i), genRandomBytes(int64(302010+i), 8192), "application/octet-stream", nil)
					}
					mustOK(t, s.Close())
					c, e := compactStore(dir, compactOptions{TargetBytes: 96 << 10})
					mustOK(t, e)
					if c.PacksWritten < 5 {
						t.Fatalf("wanted new isolated packs, got %d", c.PacksWritten)
					}
				case "compliant":
					_, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: size})
					mustOK(t, e)
				}
				dry, e := tierRebalance(dir, rebalanceOptions{TargetBytes: size})
				mustOK(t, e)
				if !dry.LiveSetOK || (work == "compliant" && len(dry.Steps) != 0) ||
					(work != "compliant" && dry.PacksRewrite == 0) ||
					(work == "moved-and-mixed" && dry.PacksWholeMove < 5) {
					t.Fatalf("workload lacks required plan: %s rewrite=%d move=%d steps=%d", work, dry.PacksRewrite, dry.PacksWholeMove, len(dry.Steps))
				}
				a := lr302Vector()
				cpu, wall := ma483CPU(t), time.Now()
				res, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: size})
				cost, elapsed := ma483CPU(t)-cpu, time.Since(wall)
				b := lr302Vector()
				mustOK(t, e)
				for i := range b {
					b[i] -= a[i]
				}
				if work == "compliant" && (b[3] != 0 || b[4] != 0) {
					t.Fatal("compliant unexpectedly entered carry batches")
				}
				if work != "compliant" && (b[3]+b[11] < 3 || b[4] < 3) {
					t.Fatalf("missing repeated native groups: %v", b)
				}
				tierCheckFixture(t, dir)
				tierAssertConverged(t, dir)
				if work == "moved-and-mixed" {
					s, e := OpenStore(dir)
					mustOK(t, e)
					for _, i := range []int{0, 31, 63, 119} {
						_, data, e := s.GetObject("site", fmt.Sprintf("cold/whole/%03d", i))
						mustOK(t, e)
						if !bytes.Equal(data, genRandomBytes(int64(302010+i), 8192)) {
							t.Fatalf("changed moved data %d", i)
						}
					}
					mustOK(t, s.Close())
				}
				if os.Getenv("MA628_SPILL") == "1" && work != "compliant" && (b[12] == 0 || b[11] != 0) {
					t.Fatalf("fixed locator could reuse, or was not exercised: %v", b)
				}
				if os.Getenv("MA628_EXPECT_SKIP") == "1" && work == "mixed" && b[11] == 0 {
					t.Fatal("resident mixed case never reused")
				}
				s, e := OpenStore(dir)
				mustOK(t, e)
				type packProof struct {
					Tier, ID string
					Sum      [32]byte
				}
				format := s.formatSnapshot().StoreFormatVersion
				mustOK(t, s.Close())
				files, e := listPackInventory(dir, format)
				mustOK(t, e)
				proof := make([]packProof, 0, len(files))
				for _, p := range files {
					data, e := os.ReadFile(p.path)
					mustOK(t, e)
					proof = append(proof, packProof{p.t.String(), p.name, sha256.Sum256(data)})
				}
				sort.Slice(proof, func(i, j int) bool {
					if proof[i].Tier != proof[j].Tier {
						return proof[i].Tier < proof[j].Tier
					}
					return proof[i].ID < proof[j].ID
				})
				rj, e := json.Marshal(res)
				mustOK(t, e)
				pj, e := json.Marshal(proof)
				mustOK(t, e)
				t.Logf("MA628 work=%s target=%d cpuNS=%d wallNS=%d reload=%d openedIndexes=%d inventoryNS=%d before=%d after=%d moveDirty=%d preNS=%d postNS=%d carryNS=%d final=%d finalNS=%d whole=%d removed=%d writtenB=%d skip=%d fixed=%d report=%x fileSet=%x", work, size, cost, elapsed, b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7], b[8], b[9], b[10], res.PacksMoved, res.PacksDeleted, res.BytesWritten, b[11], b[12], sha256.Sum256(rj), sha256.Sum256(pj))
			})
		}
	}
}
