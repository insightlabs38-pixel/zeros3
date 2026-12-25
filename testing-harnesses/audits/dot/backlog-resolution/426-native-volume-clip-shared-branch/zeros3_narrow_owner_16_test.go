package main

// Exact owner test helper declarations extracted from zeros3_df146_test.go.
import (
	"fmt"
	"encoding/hex"
	"net/http"
	"io"
	"encoding/json"
	"strings"
	"net/url"
)

type df146Lab struct {
	*df143Lab
	dir string
}

func (l *df146Lab) reopen() {
	l.t.Helper()
	l.ts.Close()
	if err := l.srv.store.Close(); err != nil {
		l.t.Fatal(err)
	}
	s, err := OpenStore(l.dir)
	if err != nil {
		l.t.Fatal(err)
	}
	l.df143Lab = newDF143Lab(l.t, s)
}

func (l *df146Lab) checkpointed() {
	l.t.Helper()
	if err := l.srv.store.nsConsolidate(true); err != nil {
		l.t.Fatal(err)
	}
	l.reopen()
	if l.srv.store.superseded.floor == 0 {
		l.t.Fatal("the store replayed its whole journal: no checkpoint was used")
	}
}

type df146Reply struct {
	code          int
	body, outcome string
	h             http.Header
}

func (l *df146Lab) op(id, method, key string, body []byte, hdr map[string]string) df146Reply {
	l.t.Helper()
	h := map[string]string{operationIDHeader: id}
	for k, v := range hdr {
		h[k] = v
	}
	code, b, rh := l.do(method, key, body, h)
	return df146Reply{code, b, rh.Get(operationHeader), rh}
}

func (l *df146Lab) want(what string, r df146Reply, code int, outcome string) {
	l.t.Helper()
	if r.code != code || r.outcome != outcome {
		l.t.Fatalf("%s: %d %q %s, want %d %q", what, r.code, r.outcome, r.body, code, outcome)
	}
}

func (l *df146Lab) state(key string) string {
	l.t.Helper()
	s := l.srv.store
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.objFind("b", key)
	rows, herr := s.histFind("b", key)
	if err != nil || herr != nil {
		l.t.Fatal(err, herr)
	}
	out := fmt.Sprintf("journal %d rows %d", s.journal.end.Load(), len(rows))
	if cur != nil {
		out += " root " + cur.manifestUUID
	}
	return out
}

func (l *df146Lab) status(key, id, extra string) operationStatus {
	l.t.Helper()
	q := "?bucket=b&key=" + url.QueryEscape(key) + "&id=" + id + extra
	resp := doSignedRequest(l.t, l.ts.Client(), l.ts.URL, l.signer, http.MethodGet, zeros3OperationPath+q, nil, nil)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var st operationStatus
	if err := json.Unmarshal(b, &st); err != nil || resp.StatusCode != http.StatusOK {
		l.t.Fatalf("status of %s: %d %s", key, resp.StatusCode, b)
	}
	return st
}

func (l *df146Lab) upload(key string, parts ...[]byte) (id, complete string) {
	l.t.Helper()
	code, body, _ := l.do(http.MethodPost, key+"?uploads", nil, map[string]string{"Content-Type": "x/mp"})
	_, rest, _ := strings.Cut(body, "<UploadId>")
	id, _, _ = strings.Cut(rest, "<")
	if code != 200 || id == "" {
		l.t.Fatalf("create upload: %d %s", code, body)
	}
	var sb strings.Builder
	for i, p := range parts {
		code, body, h := l.do(http.MethodPut, fmt.Sprintf("%s?partNumber=%d&uploadId=%s", key, i+1, id), p, nil)
		if code != 200 {
			l.t.Fatalf("part: %d %s", code, body)
		}
		fmt.Fprintf(&sb, "<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", i+1, h.Get("Etag"))
	}
	return id, "<CompleteMultipartUpload>" + sb.String() + "</CompleteMultipartUpload>"
}

func (l *df146Lab) size(key string) int {
	if cur, err := l.srv.store.lookupObject("b", key); err == nil {
		return int(cur.size)
	}
	return 0
}

func (l *df146Lab) commit(id, key, from string, edit func(*syncCommitRequest)) df146Reply {
	l.t.Helper()
	_, sm, err := l.srv.store.headServed("b", from)
	if err != nil {
		l.t.Fatal(err)
	}
	req := syncCommitRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm,
		Bucket: "b", Key: key, ContentType: "x/commit", Metadata: map[string]string{"m": "1"}, OperationID: id}
	for i := range sm.chunkCount() {
		req.Chunks = append(req.Chunks, syncChunkDescriptor{SHA256: hex.EncodeToString(sm.sums[i*32 : i*32+32]), Length: sm.length(i)})
	}
	if edit != nil {
		edit(&req)
	}
	b, _ := json.Marshal(req)
	resp := doSignedRequest(l.t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, zeros3SyncCommitPath, b, nil)
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	r := df146Reply{resp.StatusCode, string(out), resp.Header.Get(operationHeader), resp.Header}
	if r.code == 200 {
		var ack syncCommitResponse
		if err := json.Unmarshal(out, &ack); err != nil || ack.Operation != r.outcome {
			l.t.Fatalf("commit reply %s, header %q", out, r.outcome)
		}
		r.h.Set("Etag", ack.ETag+ack.VersionID)
	}
	return r
}

func (l *df146Lab) must(method, key string, body []byte, hdr map[string]string) http.Header {
	l.t.Helper()
	code, msg, h := l.do(method, key, body, hdr)
	if code/100 != 2 {
		l.t.Fatalf("%s %s: %d %s", method, key, code, msg)
	}
	return h
}
