package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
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

func TestTypedParquetCLIHelper5140(t *testing.T) {
	if os.Getenv("ZS_CLI_HELPER5140") != "1" {
		return
	}
	at := slices.Index(os.Args, "--")
	if at < 0 {
		os.Exit(3)
	}
	runTyped(os.Args[at+1:])
	os.Exit(0)
}
func TestTypedParquetEndpoint5140(t *testing.T) {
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
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5140"), "fixtures/pypi4979/events.jsonl.gz"))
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
	head, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "payload", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 3, Name: "note", Type: TypedType{Kind: TypedText}, Since: 1, Nullable: true, Optional: true}}}, "parquet page actual source")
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
	creds := Credentials{AccessKeyID: "test-typed-parquet-admin", SecretAccessKey: "owned-test-typed-stream-key"}
	server := NewServer(s, creds, defaultRegion)
	srv := httptest.NewServer(server)
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: defaultRegion, HTTPClient: srv.Client()}
	online := func() (syncClientConfig, bool) { return cfg, true }
	makeQ := func(gen uint64, after string) url.Values {
		q := url.Values{"id": {root.ID}, "compression": {"snappy"}}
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
		x, e := rd.WriteParquet(&b, TypedScan{Limit: 17, After: after}, 2048, 16<<20, "snappy")
		must(e)
		return b.Bytes(), x
	}
	one, first := exact("")
	q := makeQ(root.Gen, "")
	var out bytes.Buffer
	next, e := typedParquetCLI(ctx, "", online, q, &out)
	must(e)
	if next != first.Next || !bytes.Equal(out.Bytes(), one) {
		t.Fatal("first exact stream")
	}
	must(os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5140"), "first.parquet"), out.Bytes(), 0600))
	// Omitted codec uses the qualified Snappy default; explicit none/Zstd
	// must be honored through the same signed route.
	defaultQ := makeQ(root.Gen, "")
	defaultQ.Del("compression")
	out.Reset()
	dn, e := typedParquetCLI(ctx, "", online, defaultQ, &out)
	must(e)
	if dn != first.Next || !bytes.Equal(out.Bytes(), one) {
		t.Fatal("default codec")
	}
	for _, codec := range []string{"none", "zstd"} {
		rd, e := s.TypedOpen(root.ID, root.Gen)
		must(e)
		var expect bytes.Buffer
		st, e := rd.WriteParquet(&expect, TypedScan{Limit: 17}, 2048, 16<<20, codec)
		must(e)
		must(rd.Close())
		tq := makeQ(root.Gen, "")
		tq.Set("compression", codec)
		out.Reset()
		n, e := typedParquetCLI(ctx, "", online, tq, &out)
		must(e)
		if n != st.Next || !bytes.Equal(out.Bytes(), expect.Bytes()) {
			t.Fatal("explicit codec", codec)
		}
		must(os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5140"), codec+".parquet"), out.Bytes(), 0600))
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	out.Reset()
	if _, e = s.typedParquetScan(cancelCtx, makeQ(root.Gen, "").Encode(), &out); !errors.Is(e, context.Canceled) || out.Len() != 0 {
		t.Fatal("cancel before output", e)
	}

	// The old JSON endpoint is unchanged and produces the same continuation.
	jsonQ := makeQ(root.Gen, "")
	jsonQ.Del("compression")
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
	next2, e := typedParquetCLI(ctx, "", online, q, &out)
	must(e)
	if next2 != second.Next || !bytes.Equal(two, out.Bytes()) {
		t.Fatal("continued immutable cut")
	}
	must(os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5140"), "second.parquet"), out.Bytes(), 0600))
	badQueries := []url.Values{makeQ(root.Gen+1, next), makeQ(0, "bad-token"), makeQ(0, "")}
	badQueries[2].Add("compression", "snappy")
	bad := makeQ(0, "")
	bad.Set("compression", "unknown")
	badQueries = append(badQueries, bad)
	for _, q := range badQueries {
		resp, e := cfg.signAndDoStream(ctx, http.MethodGet, zeros3RecordsPrefix+"typed/parquet?"+q.Encode(), nil, nil)
		must(e)
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode == 200 || strings.Contains(resp.Header.Get("Content-Type"), "parquet") {
			t.Fatal("unvalidated binary response", q)
		}
	}
	// A non-owner cannot reach the stream, through the same read fence.
	if !ownerOps["GET "+zeros3RecordsPrefix+"typed/parquet"] {
		t.Fatal("owner-scoped read route not registered")
	}
	q = makeQ(root.Gen, "")
	request := httptest.NewRequest(http.MethodGet, zeros3RecordsPrefix+"typed/parquet?"+q.Encode(), nil)
	request = request.WithContext(context.WithValue(request.Context(), ownScopeKey{}, &owner{id: "different"}))
	rec := httptest.NewRecorder()
	server.handleRecords(rec, request, zeros3RecordsPrefix+"typed/parquet", q.Encode(), payloadCheck{})
	if rec.Code == 200 || strings.Contains(rec.Header().Get("Content-Type"), "parquet") {
		t.Fatal("owner fence")
	}
	// A missing completion trailer cannot be mistaken for a complete page,
	// even if its body looks like a valid Parquet stream.
	stripped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apache.parquet")
		w.Write(one)
	}))
	broken := cfg
	broken.Endpoint = stripped.URL
	broken.HTTPClient = stripped.Client()
	out.Reset()
	_, e = typedParquetCLI(ctx, "", func() (syncClientConfig, bool) { return broken, true }, q, &out)
	stripped.Close()
	if e == nil {
		t.Fatal("missing receipt accepted")
	}
	srv.Close()
	must(s.Close())
	var stderr bytes.Buffer
	cmd := exec.Command(os.Args[0], "-test.run=^TestTypedParquetCLIHelper5140$", "--", "parquet", root.ID, "-store", dir, "-gen", strconv.FormatUint(root.Gen, 10), "-limit", "17", "-compression", "snappy")
	cmd.Env = append(os.Environ(), "ZS_CLI_HELPER5140=1")
	cmd.Stderr = &stderr
	got, e := cmd.Output()
	must(e)
	if !bytes.Equal(got, one) || strings.TrimSpace(stderr.String()) != first.Next {
		t.Fatal("actual offline CLI page", stderr.String(), len(got))
	}
	must(os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5140"), "cli.parquet"), got, 0600))
	t.Log("signed loopback Parquet files, ordinary JSON unchanged, exact old-root continuation, owner fence, missing trailer refusal, actual offline CLI page")
}
