package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func ok4416(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4416RealPlacementRoster(t *testing.T) {
	dir := t.TempDir()
	s, e := openStoreWith(dir, true, true, true)
	ok4416(t, e)
	defer s.Close()
	ok4416(t, s.CreateBucket("b"))
	ok4416(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}}}))
	creds := Credentials{AccessKeyID: "MA4416", SecretAccessKey: "loopback-only-fixture"}
	web := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer web.Close()
	cfg := syncClientConfig{Endpoint: web.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: web.Client()}
	values := map[string][]byte{}
	put := func(j int) {
		key := fmt.Sprintf("o-%02d", j)
		data := bytes.Repeat([]byte(fmt.Sprintf("fresh stored placement mark %02d/", j)), 4050)
		r, b, e := cfg.signAndDo(t.Context(), http.MethodPut, "/b/"+key, data, nil)
		ok4416(t, e)
		if r.StatusCode != 200 {
			t.Fatal(r.StatusCode, string(b))
		}
		values[key] = data
		s.sealSegments()
	}
	for j := range 24 {
		put(j)
	}
	check := func(label string) {
		s.maintMu.Lock()
		defer s.maintMu.Unlock()
		ep, e := s.maintBegin()
		ok4416(t, e)
		defer s.maintEnd(ep)
		jEnd, _ := s.journalEnd()
		mans, parts, e := s.journalRoots(ep.jOff, jEnd, ep.jSeq)
		ok4416(t, e)
		opt := defaultMaintOptions()
		opt.reuse, opt.Placement = true, true
		rep := MaintReport{Placement: &PlacementReport{}}
		tg, _ := s.maintPlacementTargets(rep.Placement)
		if tg == nil {
			t.Fatal("no placement policy", rep.Placement.PolicyError)
		}
		rr, e := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: jEnd}, opt, tg, &rep)
		ok4416(t, e)
		if !rr.OK() {
			t.Fatal("mark issues", rr.Issues)
		}
		st := s.packSnap()
		var order []int32
		for i, p := range st.packs {
			if !p.open && !st.isGone(uint32(i)) {
				order = append(order, int32(i))
			}
		}
		if len(order) < 12 {
			t.Fatal("insufficient actual packs", len(order))
		}
		if tg.g == nil && label == "quiet" {
			t.Fatal("quiet pass did not take real projected graph", label, rep.GraphMark)
		}
		prior := s.place
		var flips map[[32]byte]struct{}
		if tg.g != nil {
			flips = tg.g.flipP
		}
		var a, b, c PlacementReport
		want := s.ma4414PlaceClassesStock(st, order, tg, &a)
		s.place = prior
		if tg.g != nil {
			tg.g.flipP = flips
		}
		got := s.placeClasses(st, order, tg, &b)
		next := s.place
		if !reflect.DeepEqual(want, got) || a.Classified != b.Classified {
			t.Fatal("real cached classifier changed", label, a.Classified, b.Classified)
		}
		if label == "quiet" && (len(got) != len(order) || b.Classified != 0 || prior == nil) {
			t.Fatal("quiet control not exercised", label, b.Classified)
		}
		fresh := s.placeClassesFresh4416(st, order, tg, &c)
		s.place = next
		if !reflect.DeepEqual(fresh, got) {
			t.Fatal("real fresh classifier differs", label, len(fresh), len(got))
		}
		t.Logf("MA4416 %s roster=%d classified=%d full=%d", label, len(order), b.Classified, c.Classified)
	}
	check("first")
	check("prime")
	check("quiet")
	check("quiet")
	put(24)
	check("append")
	ok4416(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "warm"}}}))
	check("policy-change")
	check("prime")
	check("quiet")
	for k, v := range values {
		r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, "/b/"+k, nil, nil)
		ok4416(t, e)
		if r.StatusCode != 200 || !bytes.Equal(b, v) {
			t.Fatal("signed object changed", k, r.StatusCode)
		}
	}
}
func (s *Store) placeClassesFresh4416(st *packState, order []int32, tg *tierTargets, pr *PlacementReport) map[int32]packClass {
	out := map[int32]packClass{}
	for _, idx := range order {
		if c, e := s.classifyPack(st, idx, tg, nil); e == nil {
			out[idx] = c
			pr.Classified++
		}
	}
	return out
}
