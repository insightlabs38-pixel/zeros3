package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

var ma4396Now = time.Unix(1797500000, 0)
var ma4396Stats atomic.Int64

func ma4396Stat(path string) (os.FileInfo, error) { ma4396Stats.Add(1); return os.Stat(path) }
func ok4396(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4396AgeBounds(t *testing.T) {
	rng := rand.New(rand.NewPCG(4396, 13))
	prices := []float64{0, math.SmallestNonzeroFloat64, 1e-250, 0.001, 0.1, 10, math.MaxFloat64}
	durations := []float64{0, math.SmallestNonzeroFloat64, 0.1, 7, 90, 364, 3650}
	ages := []time.Duration{0, time.Hour, 7 * 24 * time.Hour, 30 * 24 * time.Hour, 3650 * 24 * time.Hour, 1<<63 - 1}
	for range 100000 {
		c := remoteCleaning{StorageGBMonth: prices[rng.IntN(len(prices)-1)+1], ReadGB: prices[rng.IntN(len(prices))], GetPer1000: prices[rng.IntN(len(prices))], PutPer1000: prices[rng.IntN(len(prices))], MinStorageDays: durations[rng.IntN(len(durations))], HorizonDays: durations[rng.IntN(len(durations))]}
		ok4396(t, c.validate())
		size := rng.Int64N(1<<52) + 1
		live := rng.Int64N(size + 1)
		if rng.IntN(10) == 1 {
			live = -live
		}
		lo, hi := c.clean(size, live, 0), c.clean(size, live, 1<<63-1)
		for _, a := range ages {
			g := c.clean(size, live, a)
			if lo && !g || !hi && g {
				t.Fatal("age guard wrong", c, size, live, a, lo, hi, g)
			}
		}
	}
}
func TestMA4396RealStubStat(t *testing.T) {
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "local-ma4396")
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "local-ma4396")
	dir := t.TempDir()
	cfg := remoteConfig{Endpoint: "http://127.0.0.1:1", Bucket: "archive", Region: "us-east-1", Cleaning: &remoteCleaning{StorageGBMonth: .1, ReadGB: .4}}
	ok4396(t, RemoteInit(dir, cfg))
	s, err := OpenStore(dir)
	ok4396(t, err)
	defer s.Close()
	const n, width = 300, 4
	const psize = 1_000_000
	st := &packState{packs: make([]packInfo, n*width), gone: make([]uint64, (n*width+63)/64)}
	u := make([]packUsage, 0, n*width)
	for group := range n {
		for member := range width {
			idx := group*width + member
			key := fmt.Sprintf("bundles/%064x.rpk", group)
			ID := fmt.Sprintf("%064x", idx)
			path := filepath.Join(dir, ID+".pack")
			b := &remoteBody{root: s.root, side: remoteSidecar{ID: ID, Key: key, Size: psize, Offset: int64(member) * psize, ObjectSize: psize * width}}
			registerRemoteBody(path, b)
			t.Cleanup(func() { unregisterRemoteBody(path) })
			st.packs[idx] = packInfo{id: ID, path: path, size: psize, tier: tierCold}
			role := group % 6
			// Mixed member ages select the youngest, including missing and future stubs.
			stamp := ma4396Now.Add(-26 * 7 * 24 * time.Hour)
			if role == 3 && member == 0 || role == 4 && member == 2 {
				stamp = ma4396Now.Add(time.Hour)
			}
			if role != 5 || member != 3 {
				ok4396(t, os.WriteFile(path, []byte("stat-only stub fixture"), 0600))
				ok4396(t, os.Chtimes(path, stamp, stamp))
			}
			switch role {
			case 0: // omitted usage counts the complete filled object
			case 1:
				u = append(u, packUsage{idx: int32(idx)}) // zero live, clean at age zero
			default:
				u = append(u, packUsage{idx: int32(idx), LiveRecords: 1, LiveBytes: 250000})
			}
			// Whole retired objects have no usage rows. Test a mixed-member gap separately.
			if group == n-1 {
				st.gone[idx>>6] |= 1 << uint(idx&63)
				u = u[:len(u)-1]
			}
		}
	}
	var base MaintReport
	ma4396Stats.Store(0)
	w := s.ma4396RemoteCleanStock(st, u, &base)
	stock := ma4396Stats.Load()
	if stock != n*width-width || base.RemoteCleanObjects != 2*n/6 {
		t.Fatal("fixture did not exercise decisions", stock, base.RemoteCleanObjects)
	}
	for round := range 6 {
		for j := range 2 {
			arm := (j + round) % 2
			var rep MaintReport
			var x map[int32]bool
			start := time.Now()
			ma4396Stats.Store(0)
			for range 8 {
				rep = MaintReport{}
				if arm == 0 {
					x = s.ma4396RemoteCleanStock(st, u, &rep)
				} else {
					x = s.remoteCleanSelect(st, u, &rep)
				}
			}
			elapsed := time.Since(start)
			stat := ma4396Stats.Load()
			if !reflect.DeepEqual(w, x) || base.RemoteCleanObjects != rep.RemoteCleanObjects {
				t.Fatal("selection changed", round, arm, rep.RemoteCleanObjects, base.RemoteCleanObjects)
			}
			if arm == 1 && stat >= 8*stock {
				t.Fatal("stat guard inactive", stat)
			}
			t.Logf("MA4396 round=%d arm=%d stats=%d wall_ns=%d chosen=%d", round, arm, stat, elapsed.Nanoseconds(), rep.RemoteCleanObjects)
		}
	}
}
