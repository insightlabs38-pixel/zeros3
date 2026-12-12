//go:build linux

package main

import (
	"bytes"
	"cmp"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestMA1797BoundedRepackNative(t *testing.T) {
	df56Writer(t, false)
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	data := func(i int) []byte {
		p := make([]byte, 9216+(i%4)*4096)
		r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 61})
		_, e := r.Read(p)
		mustOK(t, e)
		return p
	}
	for g := range 192 {
		for k := range 2 {
			i := 2*g + k
			_, e := s.PutObject("b", fmt.Sprintf("o-%04d", i), data(i), "application/octet-stream", nil)
			mustOK(t, e)
		}
		b, e := s.segs.rotate(func(_ uint64, _ []packEntry, _ int64) bool { return true })
		mustOK(t, e)
		if b == 0 {
			t.Fatal("missing native pack")
		}
	}
	live := func(i int) bool { return i%2 == 0 && i%14 != 0 }
	for i := range 384 {
		if !live(i) {
			mustOK(t, s.DeleteObject("b", fmt.Sprintf("o-%04d", i)))
		}
	}
	zero := 0
	pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, e)
	mustOK(t, s.ApplyHistoryPrune(&pp))
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	if !rr.OK() {
		t.Fatal("native live set")
	}
	for _, k := range []int{1, 8, 16, 32, 0} {
		want := selectRepackPacks(s.packUsagesLive(rr.liveSet()), 99, false)
		want = slices.DeleteFunc(want, func(u packUsage) bool { return u.Tier != "hot" })
		if k > 0 && len(want) > k {
			slices.SortStableFunc(want, func(a, b packUsage) int { return cmp.Compare(b.benefit(), a.benefit()) })
			want = want[:k]
		}
		got, e := s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 99, MaxSourcePacks: k, DryRun: true, Compress: false, Tier: "hot", Layout: layoutLocality})
		mustOK(t, e)
		if !slices.Equal(want, got.Selected) {
			t.Fatalf("native selection mismatch cap=%d", k)
		}
		if k > 0 && (got.PacksSelected != k || got.PacksDeferred < 120-k) {
			t.Fatal("bounded path not exercised", k, got.PacksSelected, got.PacksDeferred)
		}
	}
	_, e = s.gcOffline(true)
	mustOK(t, e)
	rr, e = s.reachabilityScan(false, nil)
	mustOK(t, e)
	got, e := s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 99, MaxSourcePacks: 8, Compress: false, Tier: "hot", Layout: layoutLocality})
	mustOK(t, e)
	if got.PacksSelected != 8 || got.PacksDeleted != 8 || got.PacksRewritten != 8 {
		t.Fatal("unexpected application counts", got.PacksSelected, got.PacksDeleted)
	}
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	h, sig := newTestServerAndSignerFor(t, s)
	checked := 0
	for i := range 384 {
		if !live(i) {
			continue
		}
		uri := fmt.Sprintf("/b/o-%04d", i)
		q := httptest.NewRequest(http.MethodGet, uri, nil)
		q.Header.Set("Range", "bytes=4096-8191")
		signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), data(i)[4096:8192]) {
			t.Fatal("read changed", i, w.Code)
		}
		checked++
	}
	t.Logf("MA1797 row selected=%d deferred=%d deleted=%d exact=%d", got.PacksSelected, got.PacksDeferred, got.PacksDeleted, checked)
}
