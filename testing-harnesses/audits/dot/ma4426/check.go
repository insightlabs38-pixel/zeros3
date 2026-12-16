package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func ok4426(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4426RealPackOrder(t *testing.T) {
	src := t.TempDir()
	creds := Credentials{AccessKeyID: "MA4426", SecretAccessKey: "fixture-loopback"}
	var s *Store
	var srv *httptest.Server
	var cli syncClientConfig
	open := func() {
		var e error
		s, e = OpenStore(src)
		ok4426(t, e)
		srv = httptest.NewServer(NewServer(s, creds, "us-east-1"))
		cli = syncClientConfig{Endpoint: srv.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: srv.Client()}
	}
	close := func() { srv.Close(); ok4426(t, s.Close()) }
	open()
	defer func() { srv.Close(); s.Close() }()
	ok4426(t, s.CreateBucket("b"))
	data := map[string][]byte{}
	put := func(j int) {
		k := fmt.Sprintf("o-%02d", j)
		p := bytes.Repeat([]byte(fmt.Sprintf("actual cold placement order %02d/", j)), 4400)
		r, b, e := cli.signAndDo(t.Context(), http.MethodPut, "/b/"+k, p, nil)
		ok4426(t, e)
		if r.StatusCode != 200 {
			t.Fatal(r.StatusCode, string(b))
		}
		s.sealSegments()
		data[k] = p
	}
	for j := range 24 {
		put(j)
	}
	cache := new(cache4420)
	check := func(label string) {
		st := s.packSnap()
		if len(st.packs) < 16 {
			t.Fatal("insufficient real pack state", len(st.packs))
		}
		for _, n := range []int{0, 1, 4, 11} {
			shown := map[[2]string]bool{}
			chosen := map[int32]bool{}
			for i, p := range st.packs {
				if n == 0 || i%13 >= n {
					shown[[2]string{p.tier.String(), p.id}] = true
				}
				if n > 0 && i%17 < n/2 {
					chosen[int32(i)] = true
				}
			}
			want := planOrder4420(st, shown, chosen)
			for range 3 {
				if got := cache.order(st, shown, chosen); !reflect.DeepEqual(got, want) {
					t.Fatal("pack order changed", label, n, len(want), len(got))
				}
			}
		}
		t.Logf("MA4426 %s actual packs=%d", label, len(st.packs))
	}
	check("resident")
	check("warm")
	put(24)
	check("append")
	close()
	r, e := tierMove(src, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	ok4426(t, e)
	t.Logf("MA4426 physical retier %+v", r)
	open()
	check("reopen-cold")
	if cold := s.packSnap().packs[0].tier; cold != tierCold {
		t.Fatal("retier not present", cold)
	}
	for k, v := range data {
		r, b, e := cli.signAndDo(t.Context(), http.MethodGet, "/b/"+k, nil, nil)
		ok4426(t, e)
		if r.StatusCode != 200 || !bytes.Equal(b, v) {
			t.Fatal("signed object changed", k, r.StatusCode)
		}
	}
}
