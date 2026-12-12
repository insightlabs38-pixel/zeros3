//go:build linux

package main

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"testing"
)

func TestMA2351CohortSetsMatch(t *testing.T) {
	for _, n := range []int{0, 1, 2, 64, 65, 128} {
		var a ma2349Roots
		b := map[string]struct{}{}
		for i := range n {
			key := scopeSnapshot.String() + "\x00bucket\x00" + fmt.Sprint(i) + "-nested"
			for range 2 {
				if len(b) <= remoteCohortKeys {
					b[key] = struct{}{}
				}
				if a.size() <= remoteCohortKeys {
					v, changed := a.add(key)
					if changed {
						a = v
					}
				}
			}
		}
		for _, ignore := range []bool{false, true} {
			if a.cohort(ignore) != remoteCohort(b, ignore) || a.size() != len(b) {
				t.Fatal("cohort grouping changed", n, ignore)
			}
		}
	}
}

func TestMA2351DryRunCohortOwnership(t *testing.T) {
	g1CDCSpecific(t, "layout")
	oldSmall, oldTarget := smallObjectSegments, directPackTarget
	directPackTarget = 256 << 10
	smallObjectSegments = false
	defer func() {
		smallObjectSegments = oldSmall
		directPackTarget = oldTarget
		ma2349Mode.Store(0)
		ma2349Capture.Store(false)
		ma2349LastPlan = nil
	}()
	for _, fixture := range []string{"sparse-cold", "broad-cold", "shared-cold"} {
		t.Run(fixture, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			rng := rand.New(rand.NewPCG(2349, 1))
			body := make([]byte, 768<<10)
			stable := make([]byte, 180<<10)
			for i := 0; i < len(stable); i += 8 {
				binary.LittleEndian.PutUint64(stable[i:], rng.Uint64())
			}
			for i := range 72 {
				for j := 0; j < len(body); j += 8 {
					binary.LittleEndian.PutUint64(body[j:], rng.Uint64())
				}
				if fixture == "shared-cold" {
					copy(body, stable)
				}
				_, e = s.PutObject("b", fmt.Sprintf("tenant-%02d/sequence/%05d", i%12, i), body, "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			var ids []string
			for _, p := range s.packSnap().packs {
				if !p.open && p.tier == tierHot {
					ids = append(ids, p.id)
				}
			}
			mustOK(t, s.Close())
			if len(ids) < 32 {
				t.Fatal("fixture unexpectedly lacks independent packs", len(ids))
			}
			slices.Sort(ids)
			move := tierMoveOptions{From: tierHot, To: tierCold, Apply: true, All: true}
			r, e := tierMove(dir, move)
			mustOK(t, e)
			if r.PacksMoved == 0 {
				t.Fatal("cold tier never populated")
			}
			backend := newDF22Remote(t)
			mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: backend.url, Bucket: backend.bucket, Region: "us-east-1"}))
			ss, e := OpenStore(dir)
			mustOK(t, e)
			defer ss.Close()
			opt := DefaultRemoteOffloadOptions()
			if fixture == "sparse-cold" {
				opt.IDs = ids[:24]
			}
			ma2349Mode.Store(0)
			ma2349Capture.Store(true)
			baseline, e := ss.remoteOffload(opt)
			mustOK(t, e)
			if baseline.Packs == 0 || !baseline.DryRun {
				t.Fatal("no plan to compare")
			}
			plan := slices.Clone(ma2349LastPlan)
			if fixture != "sparse-cold" && baseline.Bundles < 1 {
				t.Fatal("fixture did not produce a genuine multi-pack bundle", fixture, len(ids))
			}
			for _, mode := range []int{0, 4, 2, 5} {
				ma2349Mode.Store(uint32(mode))
				got, e := ss.remoteOffload(opt)
				mustOK(t, e)
				if !reflect.DeepEqual(got, baseline) || !slices.Equal(ma2349LastPlan, plan) {
					t.Fatal("dry-run cohort plan changed", fixture, mode)
				}
			}
			ma2349Capture.Store(false)
			for rep := range 7 {
				for arm := range 4 {
					mode := []int{0, 4, 2, 5}[(rep+arm)%4]
					ma2349Mode.Store(uint32(mode))
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					cpu := df72CPU()
					const rounds = 4
					for range rounds {
						got, e := ss.remoteOffload(opt)
						mustOK(t, e)
						if !reflect.DeepEqual(got, baseline) {
							t.Fatal("timed plan summary changed", fixture, mode)
						}
					}
					cpu = df72CPU() - cpu
					runtime.ReadMemStats(&after)
					t.Logf("MA2351 row fixture=%s hot-and-cold=%d cold=%d packs=%d objects=%d bundles=%d rep=%d mode=%d rounds=%d cpu=%d alloc=%d allocs=%d", fixture, len(ids), r.PacksMoved, baseline.Packs, baseline.Objects, baseline.Bundles, rep, mode, rounds, cpu, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
				}
			}
		})
	}
}
