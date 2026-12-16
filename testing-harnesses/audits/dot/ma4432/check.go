package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ok4432(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4432StablePlacementDelta(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	ok4432(t, e)
	defer s.Close()
	ok4432(t, s.CreateBucket("b"))
	creds := Credentials{AccessKeyID: "MA4432", SecretAccessKey: "loopback-signed-only"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer server.Close()
	cfg := syncClientConfig{Endpoint: server.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: server.Client()}
	put := func(j int) {
		p := bytes.Repeat([]byte(fmt.Sprintf("data for exact changed placement index %02d/", j)), 3900)
		r, b, e := cfg.signAndDo(t.Context(), http.MethodPut, fmt.Sprintf("/b/item-%02d", j), p, nil)
		ok4432(t, e)
		if r.StatusCode != 200 {
			t.Fatal(r.StatusCode, string(b))
		}
		s.sealSegments()
	}
	for j := range 20 {
		put(j)
	}
	before := s.packSnap()
	g := newLiveGraph(0)
	g.flipP = map[[32]byte]struct{}{}
	transient := map[[32]byte]tier{}
	for sha := range before.primaries() {
		if len(g.flipP) < 3 {
			g.flipP[*sha] = struct{}{}
		}
		if len(transient) < 7 {
			transient[*sha] = tierCold
		}
	}
	if len(g.flipP) != 3 || len(before.packs) < 12 {
		t.Fatal("genuine locator fixture missing", len(g.flipP), len(before.packs))
	}
	tg := &tierTargets{g: g, tr: transient}
	copyOf := func(st *packState) *packState { return &packState{packs: st.packs, levels: st.levels, gone: st.gone} }
	same := copyOf(before)
	retire := copyOf(before)
	retire.gone = append([]uint64{1}, before.gone...)
	s.place = &placeCache{g: g, st: before}
	compare := func(name string, other *packState, expects bool) {
		a, x := s.ma4432PlaceRedoStock(other, tg)
		b, y := s.placeRedo(other, tg)
		if x != y || x != expects || !reflect.DeepEqual(a, b) || (x && len(a) == 0) {
			t.Fatal(name, x, y, len(a), len(b))
		}
		t.Logf("MA4432 %s active=%t redo=%d", name, x, len(a))
	}
	compare("same snapshot", before, true)
	compare("different pointer same snapshot inputs", same, true)
	compare("retired", retire, false)
	put(20)
	after := s.packSnap()
	compare("appended", after, true)
	// Synthetic metadata rows with a real small locator isolate the roster-scan
	// term; do not infer end-to-end placement performance from this control.
	wide := copyOf(before)
	wide.packs = make([]packInfo, 32768)
	copy(wide.packs, before.packs)
	for j := len(before.packs); j < len(wide.packs); j++ {
		wide.packs[j] = packInfo{id: fmt.Sprint(j)}
	}
	s.place = &placeCache{g: g, st: wide}
	for r := range 6 {
		for j := range 2 {
			stock := (r+j)%2 == 0
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			lenPlaced := 0
			for range 32 {
				var m map[int32]bool
				var yes bool
				if stock {
					m, yes = s.ma4432PlaceRedoStock(wide, tg)
				} else {
					m, yes = s.placeRedo(wide, tg)
				}
				if !yes {
					t.Fatal("not delta")
				}
				lenPlaced += len(m)
			}
			ns := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&b)
			if lenPlaced == 0 {
				t.Fatal("no reclassification")
			}
			t.Logf("MA4432 arm_stock=%t round=%d alloc=%d wall_ns=%d redo_count=%d", stock, r, b.TotalAlloc-a.TotalAlloc, ns, lenPlaced)
		}
	}
}
