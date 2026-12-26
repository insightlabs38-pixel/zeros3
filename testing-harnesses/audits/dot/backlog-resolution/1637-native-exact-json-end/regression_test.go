package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"testing"
)

func TestBacklogExactJSONEnd1637(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	marshal := func(v any) []byte { b, e := json.Marshal(v); ok(e); return b }
	appendTail := func(b []byte, x string) []byte { return append(bytes.Clone(b), []byte(x)...) }
	check := func(name string, raw []byte, parse func([]byte) error) {
		t.Helper()
		for _, tail := range []string{"", " \r\n\t", "]", "}", " {}", " null", " \t]", "\u00a0"} {
			e := parse(appendTail(raw, tail))
			want := tail == "" || tail == " \r\n\t"
			if (e == nil) != want {
				t.Fatalf("%s tail=%q err=%v", name, tail, e)
			}
		}
		t.Logf("json1637 %s exact document and whitespace controls passed", name)
	}
	p := journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{{Bucket: "b", Key: "key", VersionIDs: []string{newUUIDv7()}}}}
	check("prune", marshal(p), func(b []byte) error { _, e := parsePruneHistoryPayload(b); return e })
	type doc struct {
		Version int    `json:"version"`
		Sum     string `json:"sha256"`
	}
	d := doc{Version: 1}
	b, e := sealJSON(&d, &d.Sum)
	ok(e)
	// The sealed form requires exact canonical bytes, including no whitespace.
	for _, tail := range []string{"", " \r\n\t", "]", "}", " {}", " null"} {
		var q doc
		e := openJSON(appendTail(b, tail), &q, &q.Sum)
		if (e == nil) != (tail == "") {
			t.Fatalf("canonical sealed JSON tail=%q: %v", tail, e)
		}
	}
	t.Log("json1637 canonical sealed JSON exact bytes preserved")
	check("volume JSON", []byte(`{"version":1}`), func(b []byte) error { var q doc; return volJSON(b, &q) })
	check("budget policy", marshal(BudgetPolicy{Version: budgetVersion}), func(b []byte) error { _, e := parseBudgetPolicy(b); return e })
	prefix := ""
	days := 30
	l := lifecycleConfig{Rules: []lifecycleSpec{{ID: "one", Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days}}}}
	check("lifecycle", marshal(l), func(b []byte) error { _, e := parseLifecycleJSON(b); return e })
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("native-history"))
	ok(s.KeepVersions("native-history"))
	_, e = s.PutObject("native-history", "key", []byte("old"), "", nil)
	ok(e)
	_, e = s.PutObject("native-history", "key", []byte("new"), "", nil)
	ok(e)
	roots, e := s.scopeRoots(scopeName("native-history", ""), nil)
	ok(e)
	var h *scopeState
	for _, root := range roots {
		if root.Kind == "history" {
			h = root.scope
			break
		}
	}
	if h == nil || !validSnapshotID(h.id) {
		t.Fatal("native history archive scope identity")
	}
	if len(h.rows) < 1 || len(h.d.Entries) < 1 {
		t.Fatal("native nonempty history")
	}
	encoded, e := encodeHistory(h)
	ok(e)
	z, e := gzip.NewReader(bytes.NewReader(encoded))
	ok(e)
	plain, e := io.ReadAll(z)
	ok(e)
	ok(z.Close())
	compress := func(b []byte) []byte {
		var out bytes.Buffer
		z := gzip.NewWriter(&out)
		_, e := z.Write(b)
		ok(e)
		ok(z.Close())
		return out.Bytes()
	}
	check("native history", plain, func(b []byte) error {
		x, e := decodeHistory(compress(b))
		if e == nil && (x.state != h.state || len(x.rows) != len(h.rows) || len(x.d.Entries) != len(h.d.Entries)) {
			t.Fatal("native identity")
		}
		return e
	})
	if _, e = decodeHistory(encoded[:len(encoded)-4]); e == nil {
		t.Fatal("unverified gzip ending")
	}
	if _, e = decodeHistory(encoded); e != nil {
		t.Fatal("original native history", e)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
