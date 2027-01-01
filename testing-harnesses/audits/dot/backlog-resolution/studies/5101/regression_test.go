package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestViewRecordsHTTP5101(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	file, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5101"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(file)
	must(e)
	sc := bufio.NewScanner(z)
	var real [][]byte
	for len(real) < 32 && sc.Scan() {
		real = append(real, bytes.Clone(sc.Bytes()))
	}
	must(sc.Err())
	must(z.Close())
	must(file.Close())
	if len(real) != 32 {
		t.Fatal("actual rows")
	}
	schema := &TypedSchema{Number: 1, Next: 3, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "payload", Type: TypedType{Kind: TypedText}, Since: 1}}}
	typed, e := s.TypedCreate(schema, "view typed HTTP")
	must(e)
	opaque, e := s.RecordsCreate("view opaque HTTP")
	must(e)
	var ta []TypedOp
	var oa []RecordOp
	for i, b := range real {
		ta = append(ta, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(b)}}})
		oa = append(oa, RecordOp{Op: "put", Key: fmt.Sprintf("%04d", i), Value: b})
	}
	tr, e := s.TypedCommit(typed.ID, &TypedBatch{Expect: typed.Gen, Ops: ta})
	must(e)
	typed = tr.Root
	or, e := s.RecordsCommit(opaque.ID, &RecordBatch{Expect: opaque.Gen, Ops: oa})
	must(e)
	opaque = or.Root
	id := newUUIDv7()
	view, e := s.ViewOpen(ViewRequest{Version: 1, View: id, TTL: 120, Members: []ViewMember{{Name: "typed", Kind: "records", ID: typed.ID}, {Name: "opaque", Kind: "records", ID: opaque.ID}}}, nil)
	must(e)
	_, e = s.TypedCommit(typed.ID, &TypedBatch{Expect: typed.Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedUint(0)}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes("new")}}}}})
	must(e)
	_, e = s.RecordsCommit(opaque.ID, &RecordBatch{Expect: opaque.Gen, Ops: []RecordOp{{Op: "put", Key: "0000", Value: []byte("new")}}})
	must(e)
	creds := Credentials{AccessKeyID: "test-view-admin", SecretAccessKey: "test-owned-view-key"}
	srv := httptest.NewServer(NewServer(s, creds, defaultRegion))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: defaultRegion, HTTPClient: srv.Client()}
	call := func(q url.Values) (int, []byte) {
		resp, b, e := cfg.signAndDo(context.Background(), http.MethodGet, zeros3ViewPath+"?"+q.Encode(), nil, nil)
		must(e)
		return resp.StatusCode, b
	}
	q := url.Values{"view": {id}, "member": {"typed"}, "scan": {"typed"}}
	var i int
	after := ""
	for {
		spec, _ := json.Marshal(map[string]any{"fields": []string{"id", "payload"}, "limit": 7, "after": after})
		q.Set("q", string(spec))
		status, b := call(q)
		if status != http.StatusOK {
			t.Fatalf("typed HTTP %d %s", status, b)
		}
		var reply struct {
			View, Cut string
			Member    ViewMember
			Reply     TypedReply
		}
		must(json.Unmarshal(b, &reply))
		if reply.View != id || reply.Cut != view.Cut || reply.Member.Generation != typed.Gen || reply.Reply.Generation != typed.Gen {
			t.Fatal("typed exact cut", reply)
		}
		for _, v := range reply.Reply.Rows {
			var row struct {
				ID      uint64 `json:"id"`
				Payload string `json:"payload"`
			}
			must(json.Unmarshal(v, &row))
			if row.ID != uint64(i) || row.Payload != string(real[i]) {
				t.Fatal("typed old source", i, row)
			}
			i++
		}
		after = reply.Reply.Next
		if after == "" {
			break
		}
	}
	if i != 32 {
		t.Fatal(i)
	}
	q = url.Values{"view": {id}, "member": {"opaque"}, "scan": {"records"}, "limit": {"11"}, "values": {"1"}}
	i = 0
	for {
		status, b := call(q)
		if status != http.StatusOK {
			t.Fatalf("opaque HTTP %d %s", status, b)
		}
		var reply struct {
			View, Cut string
			Member    ViewMember
			Reply     struct {
				Generation uint64
				Records    []struct{ Key, Value string }
				Next       *struct{ Key string }
			}
		}
		must(json.Unmarshal(b, &reply))
		if reply.Cut != view.Cut || reply.Member.Generation != opaque.Gen || reply.Reply.Generation != opaque.Gen {
			t.Fatal("opaque cut")
		}
		for _, v := range reply.Reply.Records {
			if v.Key != fmt.Sprintf("%04d", i) || v.Value != string(real[i]) {
				t.Fatal("opaque source", i)
			}
			i++
		}
		if reply.Reply.Next == nil {
			break
		}
		q.Set("after", reply.Reply.Next.Key)
	}
	if i != 32 {
		t.Fatal(i)
	}
	status, b := call(url.Values{"view": {id}})
	var normal ViewRecord
	must(json.Unmarshal(b, &normal))
	if status != 200 || normal.Cut != view.Cut {
		t.Fatal("ordinary renew", status, b)
	}
	for _, q := range []url.Values{{"view": {id}, "member": {"typed"}, "scan": {"unknown"}}, {"view": {id}, "member": {"opaque"}, "scan": {"records"}, "q": {"{}"}}, {"view": {id}, "member": {"missing"}, "scan": {"typed"}}} {
		if status, _ := call(q); status == 200 {
			t.Fatal("invalid read request accepted", q)
		}
	}
	if _, e = s.viewScanReply(context.Background(), id, "typed", "typed", &owner{id: "different"}, url.Values{}); !errors.Is(e, errNoSuchView) {
		t.Fatal("owner scope", e)
	}
	must(s.ViewEnd(id, nil))
	if status, _ := call(url.Values{"view": {id}, "member": {"typed"}, "scan": {"typed"}}); status == 200 {
		t.Fatal("ended view readable")
	}
	t.Log("actual signed loopback typed and opaque pagination, immutable cut after head changes, scope, invalid mode and ended view exact")
}
