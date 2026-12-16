package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestMA4398RemoteCleaningHoldout(t *testing.T) {
	creds := Credentials{AccessKeyID: "MA4398", SecretAccessKey: "local-signed-fixture"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	rs, e := OpenStore(t.TempDir())
	ok4396(t, e)
	defer rs.Close()
	ok4396(t, rs.CreateBucket("archive"))
	endpoint := httptest.NewServer(NewServer(rs, creds, "us-east-1"))
	defer endpoint.Close()
	dir := t.TempDir()
	var s *Store
	var web *httptest.Server
	var c syncClientConfig
	open := func() {
		s, e = OpenStore(dir)
		ok4396(t, e)
		web = httptest.NewServer(NewServer(s, creds, "us-east-1"))
		c = syncClientConfig{Endpoint: web.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: web.Client()}
	}
	finish := func() { web.Close(); ok4396(t, s.Close()) }
	defer func() {
		if web != nil {
			web.Close()
			s.Close()
		}
	}()
	open()
	ok4396(t, s.CreateBucket("b"))
	gen := rand.New(rand.NewPCG(4398, 17))
	bodies := map[string][]byte{}
	const size = 1_200_000
	req := func(method, key string, body []byte) []byte {
		r, data, e := c.signAndDo(t.Context(), method, "/b/"+key, body, nil)
		ok4396(t, e)
		status := 200
		if method == http.MethodDelete {
			status = 204
		}
		if r.StatusCode != status {
			t.Fatal(method, key, r.StatusCode, string(data))
		}
		return data
	}
	for i := range 20 {
		b := make([]byte, size)
		for j := range b {
			b[j] = byte(gen.Uint32())
		}
		if i%2 == 1 {
			copy(b[:size/3], bodies[fmt.Sprintf("obj-%02d", i-1)][:size/3])
		}
		k := fmt.Sprintf("obj-%02d", i)
		bodies[k] = b
		req(http.MethodPut, k, b)
		s.sealSegments()
	}
	finish()
	_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	ok4396(t, e)
	cfg := remoteConfig{Endpoint: endpoint.URL, Bucket: "archive", Prefix: "ma4398", Region: "us-east-1", Cleaning: &remoteCleaning{StorageGBMonth: .1, ReadGB: .2}}
	ok4396(t, RemoteInit(dir, cfg))
	open()
	oo := DefaultRemoteOffloadOptions()
	oo.Apply = true
	oo.ignoreCohorts = true
	oo.BundleBelow = 2 << 20
	oo.BundleTarget = 5 << 20
	oo.BundleSpan = time.Hour
	before, e := s.remoteOffload(oo)
	ok4396(t, e)
	if before.Packs < 8 || before.Bundles < 2 || before.VerifyBytes != before.ObjectBytes {
		t.Fatalf("not genuine bundled layout: %+v", before)
	}
	compare := func(label string) (int64, int64, int) {
		rr, e := s.reachabilityScan(false, nil)
		ok4396(t, e)
		if !rr.OK() {
			t.Fatal("bad live set", rr.Issues)
		}
		st := s.packSnap()
		u := s.packUsages(rr.live())
		var a, b MaintReport
		ma4396Stats.Store(0)
		x := s.ma4396RemoteCleanStock(st, u, &a)
		n := ma4396Stats.Load()
		ma4396Stats.Store(0)
		y := s.remoteCleanSelect(st, u, &b)
		m := ma4396Stats.Load()
		if !reflect.DeepEqual(x, y) || a.RemoteCleanObjects != b.RemoteCleanObjects || n == 0 {
			t.Fatal("genuine remote choices changed", label, n, m, a.RemoteCleanObjects, b.RemoteCleanObjects)
		}
		t.Logf("MA4398 genuine %s packs=%d bundles=%d stats=%d/%d chosen=%d", label, before.Packs, before.Bundles, n, m, a.RemoteCleanObjects)
		return n, m, a.RemoteCleanObjects
	}
	if n, m, _ := compare("all-live"); n <= m {
		t.Fatal("all-live stub checks not avoided", n, m)
	}
	for j := 0; j < 20; j += 2 {
		k := fmt.Sprintf("obj-%02d", j)
		req(http.MethodDelete, k, nil)
		delete(bodies, k)
	}
	finish()
	zero := 0
	_, e = pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
	ok4396(t, e)
	open()
	setAges := func(allOld bool) {
		st := s.packSnap()
		for i, p := range st.packs {
			if remoteBodyAt(p.path) == nil {
				continue
			}
			stamp := ma4396Now.Add(-26 * 7 * 24 * time.Hour)
			if !allOld && i%3 == 1 {
				stamp = ma4396Now.Add(time.Hour)
			}
			ok4396(t, os.Chtimes(p.path, stamp, stamp))
		}
	}
	setAges(false)
	compare("pruned-mixed-age")
	setAges(true)
	compare("pruned-old")
	for k, v := range bodies {
		if got := req(http.MethodGet, k, nil); !bytes.Equal(got, v) {
			t.Fatal("signed remote read changed", k)
		}
	}
	t.Log("MA4398 exact signed remote reads after reopen")
}
