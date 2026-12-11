package main

import (
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"testing"
	"time"
)

func TestMA1442CleanProbeScratch(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	liveIDs := map[string]bool{}
	sizes := []int{600, 24, 1200, 72, 4500, 400, 80, 1000, 80, 1400, 24, 900, 520}
	used := map[string]int32{}
	for p, count := range sizes {
		b, e := s.newPackBuilder(tierHot, nil, count)
		mustOK(t, e)
		for i := 0; i < count; i++ {
			seed := 10000000 + p*10000 + i
			n := 128 + (i*53+p*71)%1800
			data := b4Body(seed, n)
			if (i+p)%5 < 2 {
				data = df72Text(seed, n)
			}
			h := sha256.Sum256(data)
			b.Add(h, data)
			if i%5 != 0 {
				liveIDs[hex.EncodeToString(h[:])] = true
			}
		}
		path, es, e := b.Finish()
		mustOK(t, e)
		info, e := s.publishPack(tierHot, path, es)
		mustOK(t, e)
		used[info.id] = int32(p)
	}
	st, live := s.packSnap(), liveSetFromMap(liveIDs)
	us := s.packUsagesLive(live)
	if len(us) != len(sizes) {
		t.Fatal("pack count", len(us))
	}
	ordered := make([]packUsage, len(us))
	for _, u := range us {
		x, ok := used[u.ID]
		if !ok || !u.rawCandidate() || sizes[x] != u.Records {
			t.Fatal("fixture pack", u.ID)
		}
		ordered[x] = u
	}
	type ev struct {
		value float64
		delta int64
		err   error
	}
	type sampler struct {
		saving func(packUsage, int64) (float64, error)
		close  func()
		read   *int64
	}
	create := func(i int) sampler {
		switch i {
		case 0:
			r := newMA1442Stock(st, live, 0)
			return sampler{r.saving, r.close, &r.read}
		case 1:
			r := newMA1439Sampler(st, live, 0)
			return sampler{r.saving, r.close, &r.read}
		default:
			r := newRawSampler(st, live, 0)
			return sampler{r.saving, r.close, &r.read}
		}
	}
	run := func(r sampler, us []packUsage, cap int64, out []ev) {
		for i, u := range us {
			from := *r.read
			x, e := r.saving(u, cap-(from))
			if e != nil && e != errRawSampleBudget {
				t.Fatal(e)
			}
			out[i] = ev{x, *r.read - from, e}
		}
	}
	cohorts := []struct {
		name string
		us   []packUsage
	}{
		{"one-tiny", ordered[1:2]}, {"one-medium", ordered[:1]},
		{"one-large", ordered[4:5]}, {"two-medium", []packUsage{ordered[0], ordered[2]}},
		{"fixed-mixed", ordered}, {"large-first", append([]packUsage{ordered[4]}, append(append([]packUsage{}, ordered[:4]...), ordered[5:]...)...)},
	}
	for _, co := range cohorts {
		for _, cap := range []int64{0, 4 << 20} {
			want, buf := make([]ev, len(co.us)), make([]ev, len(co.us))
			old := create(0)
			run(old, co.us, cap, want)
			old.close()
			for arm := 1; arm < 3; arm++ {
				r := create(arm)
				run(r, co.us, cap, buf)
				r.close()
				for i, x := range buf {
					if x != want[i] {
						t.Fatalf("cohort %s arm %d index %d mismatch %#v vs %#v", co.name, arm, i, x, want[i])
					}
				}
			}
			if testing.Short() {
				continue
			}
			for p := 0; p < 7; p++ {
				for j := 0; j < 3; j++ {
					arm := (j + p) % 3
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					start := time.Now()
					const reps = 3
					for i := 0; i < reps; i++ {
						r := create(arm)
						run(r, co.us, cap, buf)
						r.close()
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&post)
					t.Logf("MA1442 cohort=%s cap=%d pair=%d arm=%d ns=%d bytes=%d allocs=%d", co.name, cap, p, arm, elapsed.Nanoseconds()/reps, (post.TotalAlloc-pre.TotalAlloc)/reps, (post.Mallocs-pre.Mallocs)/reps)
				}
			}
		}
	}
}
