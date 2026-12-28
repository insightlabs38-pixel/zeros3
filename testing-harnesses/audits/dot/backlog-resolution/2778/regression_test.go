package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogConsumerValidated2778(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	rule := ConsumeRule{Key: "key", ID: "id", Time: "t", TimeFormat: "unix", Delete: "op=delete"}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2329/large-events.jsonl")
	must(e)
	verify := func(kind string, v []byte) {
		m, e := os.ReadFile("/tmp/zs-resume/studies/2329/" + kind + "-manifest.json")
		must(e)
		var x struct {
			SHA string `json:"events_sha256"`
		}
		must(json.Unmarshal(m, &x))
		if fmt.Sprintf("%x", sha256.Sum256(v)) != x.SHA {
			t.Fatal("exact source event identity", kind)
		}
	}
	verify("large", raw)
	// Actual public-derived deterministic event rows plus independent controls
	// for escaped/duplicate names, non-objects, null, invalid and nested values.
	lines := bytes.Split(raw, []byte("\n"))
	if len(lines) < 30000 {
		t.Fatal("actual source cohort missing", len(lines))
	}
	controlled := [][]byte{[]byte(`{"key":"a","id":"one","t":12,"op":"put"}`), []byte(`{"key":"b","key":"c","id":"two","t":13,"op":"delete"}`), []byte(`{"k\u0065y":"é","id":"three","t":null,"op":"put"}`), []byte(`{"key":null,"id":"missing"}`), []byte(`{"key":"","id":"","t":"14","op":null}`), []byte(`{"key":{"x":1},"id":[1,2],"t":15,"op":"put"}`), []byte(`{"key":"broken"`), []byte(`null`), []byte(`[]`), []byte(`"string"`), []byte(`{"key":"a","id":"one","t":99,"op":"delete"}`), nil}
	lines = append(lines, controlled...)
	var priorP, P ConsumeProgress
	var priorPut, priorAdd map[string][]byte
	for rep, arm := range []bool{false, true, true, false} {
		s, e := newConsumeState(ConsumeProgress{Version: 1, Rule: rule, Shards: 256}, nil)
		must(e)
		at := time.Now()
		off := int64(0)
		for _, line := range lines {
			if arm {
				must(s.apply(off, line))
			} else {
				must(stockConsumeApply2778(s, off, line))
			}
			off += int64(len(line) + 1)
		}
		wall := time.Since(at)
		put, add, e := s.files(true)
		must(e)
		P = s.p
		if rep == 0 {
			priorP = P
			priorPut = put
			priorAdd = add
		} else if !reflect.DeepEqual(priorP, P) || !reflect.DeepEqual(priorPut, put) || !reflect.DeepEqual(priorAdd, add) {
			t.Fatal("exact state/progress/ID output", rep)
		}
		t.Logf("actual source event apply rep=%d candidate=%v lines=%d wall=%s counts=%+v", rep, arm, len(lines), wall, P.Counts)
	}
	// Nested valid field paths share the existing scanner/fallback semantics.
	nestedRule := ConsumeRule{Key: "meta.key", ID: "meta.id", Time: "meta.t", TimeFormat: "unix", Delete: "meta.op=delete"}
	a, e := newConsumeState(ConsumeProgress{Version: 1, Rule: nestedRule, Shards: 16}, nil)
	must(e)
	b, e := newConsumeState(ConsumeProgress{Version: 1, Rule: nestedRule, Shards: 16}, nil)
	must(e)
	for i, line := range controlled {
		n := []byte(fmt.Sprintf("{\"meta\":%s}", line))
		must(stockConsumeApply2778(a, int64(i), n))
		must(b.apply(int64(i), n))
	}
	ap, ai, e := a.files(true)
	must(e)
	bp, bi, e := b.files(true)
	must(e)
	if !reflect.DeepEqual(ap, bp) || !reflect.DeepEqual(ai, bi) || !reflect.DeepEqual(a.p, b.p) {
		t.Fatal("exact nested controls")
	}
	// Actual existing signed local native stream state client and resume,
	// original independent real public-derived events.
	events, e := os.ReadFile(filepath.Join("/tmp/zs-resume/studies/2329", "small-events.jsonl"))
	must(e)
	verify("small", events)
	st, e := OpenStore(t.TempDir())
	must(e)
	defer st.Close()
	must(st.CreateBucket("events"))
	cred := Credentials{AccessKeyID: "LOCAL2778", SecretAccessKey: "ActualDjangoValidation"}
	srv := httptest.NewServer(NewServer(st, cred, "us-east-1"))
	defer srv.Close()
	cc := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	uri := "s3://events/django"
	sc, e := newStreamClient(cc, uri)
	must(e)
	_, e = sc.append(t.Context(), bytes.NewReader(events), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix"}, At: -1})
	must(e)
	cfg := ConsumeConfig{Source: uri, Tree: newUUIDv7(), Rule: rule, Shards: 256}
	init, e := Consume(t.Context(), cc, cfg)
	must(e)
	_, e = sc.append(t.Context(), bytes.NewReader(events), StreamAppendConfig{At: -1})
	must(e)
	res, e := Consume(t.Context(), cc, ConsumeConfig{Tree: cfg.Tree, Source: uri})
	must(e)
	if res.Counts.Duplicates != init.Counts.Lines || res.Counts.Keys != init.Counts.Keys {
		t.Fatal("native duplicate semantics", init.Counts, res.Counts)
	}
	ck, e := CheckConsumer(t.Context(), cc, cfg.Tree, 0)
	must(e)
	if !ck.Equal {
		t.Fatal("native consumer check", ck)
	}
	v, e := st.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
