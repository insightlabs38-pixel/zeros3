package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestTypedArrowCLIHelper5111(t *testing.T) {
	if os.Getenv("ZS_CLI_HELPER5111") != "1" {
		return
	}
	at := slices.Index(os.Args, "--")
	if at < 0 {
		os.Exit(3)
	}
	runTyped(os.Args[at+1:])
	os.Exit(0)
}
func TestTypedArrowEndpoint5111(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5111"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	var actual [][]byte
	for len(actual) < 128 && sc.Scan() {
		actual = append(actual, bytes.Clone(sc.Bytes()))
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(actual) != 128 {
		t.Fatal("actual input")
	}
	head, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "payload", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 3, Name: "note", Type: TypedType{Kind: TypedText}, Since: 1, Nullable: true, Optional: true}}}, "arrow page actual source")
	must(e)
	b := TypedBatch{Expect: head.Gen}
	for i, v := range actual {
		row := TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(v)}}}
		if i%3 == 1 {
			row.Set = append(row.Set, TypedCell{ID: 3, TypedValue: TypedValue{State: TypedNull}})
		} else if i%3 == 2 {
			row.Set = append(row.Set, TypedCell{ID: 3, TypedValue: TypedBytes("note")})
		}
		b.Ops = append(b.Ops, row)
	}
	r, e := s.TypedCommit(head.ID, &b)
	must(e)
	root := r.Root
	creds := Credentials{AccessKeyID: "test-typed-arrow-admin", SecretAccessKey: "owned-test-typed-stream-key"}
	server := NewServer(s, creds, defaultRegion)
	srv := httptest.NewServer(server)
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: defaultRegion, HTTPClient: srv.Client()}
	online := func() (syncClientConfig, bool) { return cfg, true }
	makeQ := func(gen uint64, after string) url.Values {
		q := url.Values{"id": {root.ID}, "format": {"arrow"}}
		if gen != 0 {
			q.Set("gen", strconv.FormatUint(gen, 10))
		}
		x, e := json.Marshal(map[string]any{"limit": 17, "after": after})
		must(e)
		q.Set("q", string(x))
		return q
	}
	exact := func(after string) ([]byte, TypedScanned) {
		rd, e := s.TypedOpen(root.ID, root.Gen)
		must(e)
		defer rd.Close()
		var b bytes.Buffer
		x, e := rd.WriteArrowIPC(&b, TypedScan{Limit: 17, After: after}, 1024, 16<<20)
		must(e)
		return b.Bytes(), x
	}
	one, first := exact("")
	q := makeQ(root.Gen, "")
	var out bytes.Buffer
	next, e := typedArrowCLI(ctx, "", online, q, &out)
	must(e)
	if next != first.Next || !bytes.Equal(out.Bytes(), one) {
		t.Fatal("first exact stream")
	}
	must(os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5111"), "first.arrow"), out.Bytes(), 0600))
	// The old JSON endpoint is unchanged and produces the same continuation.
	jsonQ := makeQ(root.Gen, "")
	jsonQ.Del("format")
	resp, raw, e := cfg.signAndDo(ctx, http.MethodGet, zeros3RecordsPrefix+"typed/scan?"+jsonQ.Encode(), nil, nil)
	must(e)
	var ordinary TypedReply
	must(json.Unmarshal(raw, &ordinary))
	if resp.StatusCode != 200 || ordinary.Next != next || len(ordinary.Rows) != 17 {
		t.Fatal("ordinary JSON scan")
	}
	// Change the head, then omit generation on continuation; the original cut
	// still determines both metadata and data, exactly as for the JSON scan.
	_, e = s.TypedCommit(root.ID, &TypedBatch{Expect: root.Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedUint(17)}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes("new head")}}}}})
	must(e)
	two, second := exact(next)
	q = makeQ(0, next)
	out.Reset()
	next2, e := typedArrowCLI(ctx, "", online, q, &out)
	must(e)
	if next2 != second.Next || !bytes.Equal(two, out.Bytes()) {
		t.Fatal("continued immutable cut")
	}
	must(os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5111"), "second.arrow"), out.Bytes(), 0600))
	badQueries := []url.Values{makeQ(root.Gen+1, next), makeQ(0, "bad-token"), makeQ(0, "")}
	badQueries[2].Add("format", "arrow")
	bad := makeQ(0, "")
	bad.Set("format", "unknown")
	badQueries = append(badQueries, bad)
	for _, q := range badQueries {
		resp, e := cfg.signAndDoStream(ctx, http.MethodGet, zeros3RecordsPrefix+"typed/scan?"+q.Encode(), nil, nil)
		must(e)
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode == 200 || strings.Contains(resp.Header.Get("Content-Type"), "arrow") {
			t.Fatal("unvalidated binary response", q)
		}
	}
	// A non-owner cannot reach the stream, through the same read fence.
	q = makeQ(root.Gen, "")
	request := httptest.NewRequest(http.MethodGet, zeros3RecordsPrefix+"typed/scan?"+q.Encode(), nil)
	request = request.WithContext(context.WithValue(request.Context(), ownScopeKey{}, &owner{id: "different"}))
	rec := httptest.NewRecorder()
	server.handleRecords(rec, request, zeros3RecordsPrefix+"typed/scan", q.Encode(), payloadCheck{})
	if rec.Code == 200 || strings.Contains(rec.Header().Get("Content-Type"), "arrow") {
		t.Fatal("owner fence")
	}
	// A missing completion trailer cannot be mistaken for a complete page,
	// even if its body looks like a valid Arrow stream.
	stripped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apache.arrow.stream")
		w.Write(one)
	}))
	broken := cfg
	broken.Endpoint = stripped.URL
	broken.HTTPClient = stripped.Client()
	out.Reset()
	_, e = typedArrowCLI(ctx, "", func() (syncClientConfig, bool) { return broken, true }, q, &out)
	stripped.Close()
	if e == nil {
		t.Fatal("missing receipt accepted")
	}
	srv.Close()
	must(s.Close())
	var stderr bytes.Buffer
	cmd := exec.Command(os.Args[0], "-test.run=^TestTypedArrowCLIHelper5111$", "--", "scan", root.ID, "-store", dir, "-gen", strconv.FormatUint(root.Gen, 10), "-limit", "17", "-format", "arrow")
	cmd.Env = append(os.Environ(), "ZS_CLI_HELPER5111=1")
	cmd.Stderr = &stderr
	got, e := cmd.Output()
	must(e)
	if !bytes.Equal(got, one) || strings.TrimSpace(stderr.String()) != first.Next {
		t.Fatal("actual offline CLI page", stderr.String(), len(got))
	}
	must(os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5111"), "cli.arrow"), got, 0600))
	t.Log("signed loopback, JSON unchanged, exact old-root continuation, owner fence, missing trailer refusal, actual offline CLI page")
}
