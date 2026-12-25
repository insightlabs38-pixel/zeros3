package main

// DF146: durable operation receipts (X-Zeros3-Operation-Id). A mutation sent again with its operation ID
// gets the first attempt's result and changes nothing, whatever happened to the object, the server or the
// store's history since; an ID the store cannot vouch for is refused, never run.

import (
	"bytes"
	"cmp"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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
	"sync"
	"syscall"
	"testing"
	"time"
)

type df146Lab struct {
	*df143Lab
	dir string
}

func newDF146Lab(t *testing.T) *df146Lab {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "store")
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	l := &df146Lab{newDF143Lab(t, s), dir}
	t.Cleanup(func() { l.srv.store.Close() })
	return l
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

// checkpointed reopens with everything so far in the namespace checkpoint, so that replay sees none of it.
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

// op sends a request with an operation ID.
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

// state is everything a mutation of key would change, and the journal's length.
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

// df146ID is an operation ID minted age ago.
func df146ID(age time.Duration) string {
	u, _ := nsParseUUID(newUUIDv7())
	ms := uint64(time.Now().Add(-age).UnixMilli())
	binary.BigEndian.PutUint64(u[:], ms<<16|uint64(binary.BigEndian.Uint16(u[6:])))
	return string(nsAppendUUID(nil, u[:]))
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

// Every mutation that takes an operation ID, sent again after each thing that can happen to its object, in
// the same process and after a reopen with and without a checkpoint.
func TestDF146ReplayMatrix(t *testing.T) {
	base := []byte("base bytes of the object\n")
	sum := md5.Sum(base)
	type send func(l *df146Lab, id, key string) df146Reply
	kinds := []struct {
		name  string
		setup func(l *df146Lab, key string) send
	}{
		{"put", func(l *df146Lab, key string) send {
			return func(l *df146Lab, id, key string) df146Reply {
				return l.op(id, "PUT", key, []byte("put body"), map[string]string{"Content-Type": "x/put", "x-amz-meta-a": "1", "If-Match": hex.EncodeToString(sum[:])})
			}
		}},
		{"copy", func(l *df146Lab, key string) send {
			return func(l *df146Lab, id, key string) df146Reply {
				return l.op(id, "PUT", key, nil, map[string]string{"x-amz-copy-source": "/b/src"})
			}
		}},
		{"append", func(l *df146Lab, key string) send {
			return func(l *df146Lab, id, key string) df146Reply {
				return l.op(id, "PUT", key, []byte("appended\n"), map[string]string{appendOffsetHeader: strconv.Itoa(len(base))})
			}
		}},
		{"complete", func(l *df146Lab, key string) send {
			up, xml := l.upload(key, bytes.Repeat([]byte("p"), 9000))
			return func(l *df146Lab, id, key string) df146Reply {
				return l.op(id, "POST", key+"?uploadId="+up, []byte(xml), nil)
			}
		}},
		{"delete", func(l *df146Lab, key string) send {
			return func(l *df146Lab, id, key string) df146Reply { return l.op(id, "DELETE", key, nil, nil) }
		}},
		{"commit", func(l *df146Lab, key string) send {
			return func(l *df146Lab, id, key string) df146Reply { return l.commit(id, key, "src", nil) }
		}},
	}
	mutate := map[string]func(l *df146Lab, key string){
		"nothing":   func(*df146Lab, string) {},
		"overwrite": func(l *df146Lab, key string) { l.must("PUT", key, []byte("someone else"), nil) },
		"delete":    func(l *df146Lab, key string) { l.must("DELETE", key, nil, nil) },
		"append": func(l *df146Lab, key string) {
			size := l.size(key)
			for i := range 2 {
				l.must("PUT", key, []byte("more"), map[string]string{appendOffsetHeader: strconv.Itoa(size + 4*i)})
			}
		},
		"appendOverwriteDelete": func(l *df146Lab, key string) {
			size := l.size(key)
			l.must("PUT", key, []byte("more"), map[string]string{appendOffsetHeader: strconv.Itoa(size)})
			l.must("PUT", key, []byte("someone else"), nil)
			l.must("DELETE", key, nil, nil)
		},
	}
	reopens := map[string]func(l *df146Lab){"same": func(*df146Lab) {}, "replayed": (*df146Lab).reopen, "checkpointed": (*df146Lab).checkpointed,
		"sealed": func(l *df146Lab) { // the journal's history compressed into sealed segments
			l.checkpointed()
			l.ts.Close()
			l.srv.store.Close()
			if rep, err := sealJournalStore(l.dir, false, 1); err != nil {
				l.t.Fatalf("seal: %+v %v", rep, err)
			}
			s, err := OpenStore(l.dir)
			if err != nil || s.journal.log.sealedEnd() == 0 {
				l.t.Fatalf("nothing was sealed: %v", err)
			}
			l.df143Lab = newDF143Lab(l.t, s)
		},
		// DF147: the history folded into runs (DF144), read back by a lookup or by the replay.
		"folded": func(l *df146Lab) { df147Fold(l); l.checkpointed() },
		"foldedReplayed": func(l *df146Lab) {
			df147Fold(l)
			l.ts.Close()
			l.srv.store.Close()
			os.Remove(filepath.Join(l.dir, "journal", nsGenName))
			s, err := OpenStore(l.dir)
			if err != nil || s.superseded.floor != 0 {
				l.t.Fatalf("not a full replay: %v", err)
			}
			l.df143Lab = newDF143Lab(l.t, s)
		}}
	for how, reopen := range reopens {
		t.Run(how, func(t *testing.T) {
			l := newDF146Lab(t)
			l.must("PUT", "src", []byte("source of the copy"), map[string]string{"Content-Type": "x/src"})
			type sent struct {
				key, id string
				send    send
				first   df146Reply
			}
			var all []sent
			for _, k := range kinds {
				for m, change := range mutate {
					key := k.name + "/" + m
					l.must("PUT", key, base, nil)
					req := k.setup(l, key)
					x := sent{key, newUUIDv7(), req, df146Reply{}}
					if st := l.status(key, x.id, ""); st.State != operationNotApplied {
						t.Fatalf("%s before: %+v", key, st)
					}
					x.first = req(l, x.id, key)
					if x.first.code/100 != 2 || x.first.outcome != operationApplied {
						t.Fatalf("%s: %+v", key, x.first)
					}
					change(l, key)
					all = append(all, x)
				}
			}
			reopen(l)
			for _, x := range all {
				before := l.state(x.key)
				r := x.send(l, x.id, x.key)
				if r.code != x.first.code || r.outcome != operationReplayed || r.h.Get("Etag") != x.first.h.Get("Etag") ||
					r.h.Get(objectSizeHeader) != x.first.h.Get(objectSizeHeader) {
					t.Fatalf("%s: retry %+v, first %+v", x.key, r, x.first)
				}
				if after := l.state(x.key); after != before {
					t.Fatalf("%s: the retry changed the store: %s, was %s", x.key, after, before)
				}
				scope := ""
				if strings.HasPrefix(x.key, "copy/") {
					scope = "&copy-source=/b/src"
				}
				if st := l.status(x.key, x.id, scope); st.State != operationApplied || st.CommittedAt == nil || time.Since(*st.CommittedAt) > time.Minute ||
					st.Deleted != strings.HasPrefix(x.key, "delete/") {
					t.Fatalf("%s: %+v", x.key, st)
				}
				// A new ID is a new operation: it is not taken for a retry.
				if st := l.status(x.key, newUUIDv7(), scope); st.State != operationNotApplied {
					t.Fatalf("%s: unused ID: %+v", x.key, st)
				}
			}
			if n := l.srv.store.superseded.scans; (how == "checkpointed" || how == "sealed" || how == "folded") != (n == 1) || n > 1 {
				t.Fatalf("the journal was read back %d times", n)
			}
			if vr, err := l.srv.store.Verify(true); err != nil || !vr.OK() {
				t.Fatalf("verify -deep: %v %+v", err, vr)
			}
		})
	}
}

// size is the length of key's object, 0 without one.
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

// One ID with other parameters is refused and changes nothing, before and after an append hid the receipt.
func TestDF146Mismatch(t *testing.T) {
	l := newDF146Lab(t)
	l.must("PUT", "src", []byte("source"), nil)
	hdr := map[string]string{"Content-Type": "x/a", "x-amz-meta-a": "1"}
	id, body := newUUIDv7(), []byte("the body")
	l.want("put", l.op(id, "PUT", "k", body, hdr), 200, operationApplied)
	apID := newUUIDv7()
	at := map[string]string{appendOffsetHeader: "8"}
	l.want("append", l.op(apID, "PUT", "k", []byte("tail"), at), 200, operationApplied)
	cmID := newUUIDv7()
	l.want("commit", l.commit(cmID, "c", "src", nil), 200, operationApplied)
	del := newUUIDv7()
	l.want("delete", l.op(del, "DELETE", "src", nil, nil), 204, operationApplied)
	before := l.state("k")
	for what, r := range map[string]df146Reply{
		"other bytes":        l.op(id, "PUT", "k", []byte("The body"), hdr),
		"other length":       l.op(id, "PUT", "k", []byte("the body."), hdr),
		"other content type": l.op(id, "PUT", "k", body, map[string]string{"Content-Type": "x/b", "x-amz-meta-a": "1"}),
		"delete":             l.op(id, "DELETE", "k", nil, nil),
		"append bytes":       l.op(apID, "PUT", "k", []byte("Tail"), at),
		"append length":      l.op(apID, "PUT", "k", []byte("tai"), at),
		"append offset":      l.op(apID, "PUT", "k", []byte("tail"), map[string]string{appendOffsetHeader: "7"}),
		"put after delete":   l.op(del, "PUT", "src", []byte("source"), nil),
		"commit type":        l.commit(cmID, "c", "c", func(r *syncCommitRequest) { r.ContentType = "x/other" }),
		"commit metadata":    l.commit(cmID, "c", "c", func(r *syncCommitRequest) { r.Metadata = nil }),
		"commit chunks":      l.commit(cmID, "c", "k", nil),
	} {
		if r.code != 400 || r.outcome != "" || !strings.Contains(r.body, "IdempotencyParameterMismatch") {
			t.Fatalf("%s: %+v", what, r)
		}
	}
	if got := l.state("k"); got != before {
		t.Fatalf("state %s, was %s", got, before)
	}
	// Bytes of the request are still checked against its own claims.
	if r := l.op(id, "PUT", "k", body, map[string]string{"Content-Type": "x/a", "x-amz-meta-a": "1", "Content-MD5": "AAAAAAAAAAAAAAAAAAAAAA=="}); r.code != 400 || !strings.Contains(r.body, "BadDigest") {
		t.Fatalf("replay with a false Content-MD5: %+v", r)
	}
	// The same ID names another operation at another key.
	l.want("other key", l.op(id, "PUT", "k2", body, hdr), 200, operationApplied)
}

// IDs the store cannot vouch for are refused and never run; malformed ones and operations without
// receipts are refused outright.
func TestDF146Refusals(t *testing.T) {
	l := newDF146Lab(t)
	l.must("PUT", "k", []byte("one"), nil)
	before := l.state("k")
	old := df146ID(operationWindow + time.Minute)
	for what, r := range map[string]df146Reply{
		"put":    l.op(old, "PUT", "k", []byte("x"), nil),
		"append": l.op(old, "PUT", "k", []byte("x"), map[string]string{appendOffsetHeader: "3"}),
		"copy":   l.op(old, "PUT", "k", nil, map[string]string{"x-amz-copy-source": "/b/k"}),
		"delete": l.op(old, "DELETE", "k", nil, nil),
		"commit": l.commit(old, "k", "k", nil),
	} {
		if r.code != 409 || r.outcome != operationUnknown || !strings.Contains(r.body, "OperationReceiptUnavailable") {
			t.Fatalf("expired %s: %+v", what, r)
		}
	}
	if st := l.status("k", old, ""); st.State != operationUnknown {
		t.Fatalf("%+v", st)
	}
	for _, id := range []string{"", "x", strings.ToUpper(newUUIDv7()), "0190a000-0000-4000-8000-000000000000", df146ID(-operationSkew - time.Minute)} {
		if r := l.op(id, "PUT", "k", []byte("x"), nil); r.code != 400 || !strings.Contains(r.body, "InvalidArgument") {
			t.Fatalf("ID %q: %+v", id, r)
		}
	}
	id := newUUIDv7()
	both := map[string]string{appendOffsetHeader: "3", appendIDHeader: "a"}
	if r := l.op(id, "PUT", "k", []byte("x"), both); r.code != 400 || !strings.Contains(r.body, "InvalidArgument") {
		t.Fatalf("operation ID and append ID: %+v", r)
	}
	for _, x := range [][2]string{{"POST", "k?uploads"}, {"PUT", "k?partNumber=1&uploadId=u"}, {"DELETE", "k?uploadId=u"}, {"POST", "?delete"}, {"PUT", ""}, {"DELETE", ""}} {
		if r := l.op(id, x[0], x[1], []byte("x"), nil); r.code != 501 || !strings.Contains(r.body, "NotImplemented") {
			t.Fatalf("%s %s: %+v", x[0], x[1], r)
		}
	}
	resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, "POST", zeros3SyncNegotiatePath, []byte("{}"), map[string]string{operationIDHeader: id})
	resp.Body.Close()
	if resp.StatusCode != 501 {
		t.Fatalf("negotiate: %d", resp.StatusCode)
	}
	if got := l.state("k"); got != before {
		t.Fatalf("state %s, was %s", got, before)
	}
	// A refused request proves that no attempt was applied, and leaves its ID usable.
	l.want("precondition", l.op(id, "PUT", "k", []byte("two"), map[string]string{"If-None-Match": "*"}), 412, operationNotApplied)
	l.want("offset", l.op(id, "PUT", "k", []byte("two"), map[string]string{appendOffsetHeader: "9"}), 400, operationNotApplied)
	l.want("no source", l.op(id, "PUT", "k", nil, map[string]string{"x-amz-copy-source": "/b/none"}), 404, operationNotApplied)
	l.want("absent delete", l.op(id, "DELETE", "none", nil, nil), 204, operationNoChange)
	l.want("absent delete again", l.op(id, "DELETE", "none", nil, nil), 204, operationNoChange)
	l.want("applied", l.op(id, "PUT", "k", []byte("two"), nil), 200, operationApplied)
	// The precondition is not judged again: it held when the operation ran.
	l.want("replayed", l.op(id, "PUT", "k", []byte("two"), map[string]string{"If-None-Match": "*"}), 200, operationReplayed)
}

// The entries of a v3 commit batch are operations of their own.
func TestDF146BatchCommit(t *testing.T) {
	l := newDF146Lab(t)
	l.must("PUT", "src", []byte("source"), nil)
	_, sm, err := l.srv.store.headServed("b", "src")
	if err != nil {
		t.Fatal(err)
	}
	batch := nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion}
	for i := range 3 {
		batch.Items = append(batch.Items, syncCommitRequest{Protocol: 1, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: fmt.Sprintf("d%d", i),
			ExpectAbsent: true, OperationID: newUUIDv7(), Chunks: []syncChunkDescriptor{{SHA256: hex.EncodeToString(sm.sums[:32]), Length: sm.length(0)}}})
	}
	send := func() (outcomes []string) {
		b, _ := json.Marshal(batch)
		resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, nativeBatchCommit, b, nil)
		defer resp.Body.Close()
		var reply nativeBatchEnvelope[nativeBatchItem]
		if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
			t.Fatal(err)
		}
		for _, it := range reply.Items {
			var ack syncCommitResponse
			json.Unmarshal(it.Body, &ack)
			outcomes = append(outcomes, fmt.Sprint(it.Status, ack.Operation))
		}
		return outcomes
	}
	if got := send(); !slices.Equal(got, []string{"200applied", "200applied", "200applied"}) {
		t.Fatal(got)
	}
	l.must("PUT", "d1", []byte("somebody else"), nil)
	l.must("DELETE", "d2", nil, nil)
	batch.Items[0].OperationID = newUUIDv7() // another operation, whose precondition no longer holds
	if got := send(); !slices.Equal(got, []string{"412", "200replayed", "200replayed"}) {
		t.Fatal(got)
	}
	if got := l.get("d1"); string(got) != "somebody else" {
		t.Fatalf("%q", got)
	}
}

// A key with a long history: the derived index of its receipts follows new versions, prunes and restarts.
func TestDF146LongHistory(t *testing.T) {
	l := newDF146Lab(t)
	ids := make([]string, 3*receiptTailsMin)
	put := func(i int, outcome string) {
		t.Helper()
		l.want(fmt.Sprint("put ", i), l.op(ids[i], "PUT", "k", fmt.Append(nil, "body ", i), nil), 200, outcome)
	}
	for i := range ids {
		if ids[i] = newUUIDv7(); i%3 == 0 {
			ids[i] = df146ID(50 * time.Hour) // out of the window: not run
			l.must("PUT", "k", fmt.Append(nil, "plain ", i), nil)
			continue
		}
		put(i, operationApplied)
	}
	replays := func() {
		t.Helper()
		was := l.state("k")
		for i := range ids {
			if i%3 != 0 {
				put(i, operationReplayed)
			} else if r := l.op(ids[i], "PUT", "k", []byte("late"), nil); r.code != 409 {
				t.Fatalf("an old ID ran: %+v", r)
			}
		}
		if now := l.state("k"); now != was {
			t.Fatalf("replays changed the key: %s, was %s", now, was)
		}
	}
	replays()
	hidden := newUUIDv7()
	l.want("before the prune", l.op(hidden, "PUT", "k", []byte("hidden"), nil), 200, operationApplied)
	rows, _ := l.srv.store.histFind("b", "k")
	l.srv.store.maintPruneHistory(0)
	if left, _ := l.srv.store.histFind("b", "k"); len(left) >= len(rows) || len(left) < receiptTailsMin {
		t.Fatalf("prune left %d of %d versions", len(left), len(rows))
	}
	for i := range 2 * receiptTailsMin { // longer again than when the index last looked
		l.must("PUT", "k", fmt.Append(nil, "more ", i), nil)
	}
	l.want("archived since", l.op(hidden, "PUT", "k", []byte("hidden"), nil), 200, operationReplayed)
	replays()
	fresh := newUUIDv7()
	l.want("a new one", l.op(fresh, "PUT", "k", []byte("fresh"), nil), 200, operationApplied)
	for range 2 {
		replays()
		l.want("again", l.op(fresh, "PUT", "k", []byte("fresh"), nil), 200, operationReplayed)
		l.checkpointed()
	}
	// An append hides the base's receipt also behind a long history.
	last := newUUIDv7()
	l.want("append", l.op(last, "PUT", "k", []byte("+"), map[string]string{"x-amz-write-offset-bytes": "5"}), 200, operationApplied)
	l.must("PUT", "k", []byte("over"), nil)
	l.want("hidden", l.op(fresh, "PUT", "k", []byte("fresh"), nil), 200, operationReplayed)
	replays()
}

// Attempts of one operation that run together: one is applied, the others wait their turn with SlowDown or
// replay it. A new attempt never reuses the UUID of one that failed.
func TestDF146ConcurrentAttempts(t *testing.T) {
	l := newDF146Lab(t)
	const ops, attempts = 12, 6
	var wg sync.WaitGroup
	applied := make([]int, ops)
	var mu sync.Mutex
	l.must("PUT", "log", nil, nil)
	for i := range ops {
		id, body := newUUIDv7(), []byte(fmt.Sprintf("operation %d", i))
		for range attempts {
			wg.Go(func() {
				for {
					r := l.op(id, "PUT", "k", body, nil)
					if r.code == 503 {
						time.Sleep(time.Millisecond)
						continue
					}
					if r.code != 200 || r.outcome != operationApplied && r.outcome != operationReplayed {
						t.Errorf("%+v", r)
					}
					if r.outcome == operationApplied {
						mu.Lock()
						applied[i]++
						mu.Unlock()
					}
					return
				}
			})
		}
	}
	wg.Wait()
	for i, n := range applied {
		if n != 1 {
			t.Fatalf("operation %d applied %d times", i, n)
		}
	}
	rows, _ := l.srv.store.histFind("b", "k")
	if len(rows) != ops-1 {
		t.Fatalf("%d versions archived by %d operations", len(rows), ops)
	}
	seen := map[string]bool{}
	op, err := l.srv.store.newOperation("b", "k", "", newUUIDv7())
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if rec, err := op.begin(-1); rec != nil || err != nil {
			t.Fatal(rec, err)
		}
		u := op.uuid(operationRoot)
		if seen[u] {
			t.Fatal("a failed attempt's UUID was used again")
		}
		seen[u] = true
		op.end()
		op.minted = 0 // as a new request
	}
}

// Only UUIDs of operations carry marks, and Append-Id UUIDs none.
func TestDF146Marks(t *testing.T) {
	for i := range 20000 {
		id := newUUIDv7()
		if i%2 == 0 {
			id = appendUUID(appendIdentity("b", "k", strconv.Itoa(i), 0))
		}
		if k := operationMarked(id, 0); k != operationNone {
			t.Fatalf("%s is marked %d", id, k)
		}
	}
	for k := operationRoot; k < operationKinds; k++ {
		var tail [8]byte
		binary.BigEndian.PutUint64(tail[:], uint64(0x9234567890abcdef)+uint64(k))
		id := operationUUID(tail, k, 1_800_000_000_000)
		u, ok := nsParseUUID(id)
		if kind, ms := operationKind(u); !ok || kind != k || ms != 1_800_000_000_000 {
			t.Fatalf("%s: kind %d at %d", id, kind, ms)
		}
		if operationMarked(id, 1_800_000_000_001) != operationNone {
			t.Fatal("too old, and still marked")
		}
	}
}

// Pruning keeps the versions that carry receipts, and roots that stand for replaced ones, for as long as
// their operations may be retried, and nothing else.
func TestDF146PruneKeepsReceipts(t *testing.T) {
	l := newDF146Lab(t)
	l.must("PUT", "k", []byte("plain 1"), nil)
	l.must("PUT", "k", []byte("plain 2"), nil)
	id := newUUIDv7()
	l.want("put", l.op(id, "PUT", "k", []byte("mine"), nil), 200, operationApplied)
	l.must("PUT", "k", []byte("+more"), map[string]string{appendOffsetHeader: "4"}) // hides the receipt
	l.must("PUT", "k", []byte("plain 3"), nil)
	del := newUUIDv7()
	l.want("delete", l.op(del, "DELETE", "k", nil, nil), 204, operationApplied)
	// An operation of long ago: its receipt has expired and goes like any version.
	s := l.srv.store
	var tail [8]byte
	tail[0] = 0x80
	stale := operationUUID(tail, operationRoot, time.Now().Add(-operationRetention-time.Minute).UnixMilli())
	s.mu.Lock()
	rows, _ := s.histFind("b", "k")
	if len(rows) != 4 {
		t.Fatalf("%d versions", len(rows))
	}
	rows[0].manifestUUID = stale
	s.mu.Unlock()
	zero := 0
	for _, opt := range []historyPruneOptions{{Bucket: "b", KeepLast: &zero}, {Bucket: "b", Key: "k", KeepLast: &zero}, {Bucket: "b", OlderThan: time.Nanosecond}} {
		res, err := s.PlanHistoryPrune(opt)
		if err != nil || res.HistoricalSelected != 2 || res.ReceiptsRetained != 2 || res.HistoricalRetained != 2 {
			t.Fatalf("plan: %+v %v", res, err)
		}
	}
	s.maintPruneHistory(0)
	if rows, _ = s.histFind("b", "k"); len(rows) != 2 {
		t.Fatalf("%d versions left", len(rows))
	}
	l.want("put again", l.op(id, "PUT", "k", []byte("mine"), nil), 200, operationReplayed)
	l.want("delete again", l.op(del, "DELETE", "k", nil, nil), 204, operationReplayed)
	l.reopen()
	l.want("put after reopen", l.op(id, "PUT", "k", []byte("mine"), nil), 200, operationReplayed)
}

// The log of superseded roots under its bound, and the journal behind it: what was dropped is read back,
// and what the journal's tail does not reach is unknown, never "not applied".
func TestDF146SupersededLog(t *testing.T) {
	l := newDF146Lab(t)
	s := l.srv.store
	var ids []string
	size := 0
	for i := range 6 {
		id, b := newUUIDv7(), []byte(fmt.Sprintf("record %d\n", i))
		ids = append(ids, id)
		l.want("append", l.op(id, "PUT", "log", b, map[string]string{appendOffsetHeader: strconv.Itoa(size)}), 200, operationApplied)
		size += len(b)
	}
	retry := func(i int) df146Reply {
		return l.op(ids[i], "PUT", "log", []byte(fmt.Sprintf("record %d\n", i)), map[string]string{appendOffsetHeader: strconv.Itoa(9 * i)})
	}
	want := func(what string, scans int) {
		t.Helper()
		for i := range ids {
			l.want(what, retry(i), 200, operationReplayed)
		}
		if s.superseded.scans != scans {
			t.Fatalf("%s: %d scans, want %d", what, s.superseded.scans, scans)
		}
	}
	want("in memory", 0)
	s.superseded.mu.Lock() // as after a restart from a checkpoint, or 65,536 replaced roots later
	forget := func() {
		s.superseded.order, s.superseded.index, s.superseded.first = nil, nil, 0
		s.superseded.floor, s.superseded.reach = time.Now().UnixMilli(), 0
	}
	forget()
	s.superseded.mu.Unlock()
	want("read back", 1)

	// A journal whose tail holds only a restored old root proves nothing about the time before it.
	_, ancient, err := s.HeadObject("b", "log")
	if err != nil {
		t.Fatal(err)
	}
	ancient.ManifestUUID = df146ID(3 * time.Hour)
	ancient.VersionID = ancient.ManifestUUID
	if _, _, err := s.publish(publicationIntent{bucket: "b", key: "log", man: ancient}); err != nil {
		t.Fatal(err)
	}
	l.must("PUT", "log", []byte("overwritten"), nil)
	rows, _ := s.histFind("b", "log")
	version := rows[len(rows)-1].versionID
	l.must("DELETE", "log", nil, nil)
	start := s.journal.end.Load()
	if _, _, err := s.RestoreObjectVersion("b", "log", version); err != nil {
		t.Fatal(err)
	}
	old := supersededScanBytes
	defer func() { supersededScanBytes = old }()
	supersededScanBytes = s.journal.end.Load() - start
	forget()
	if r := l.op(newUUIDv7(), "PUT", "log", []byte("x"), nil); r.code != 409 || r.outcome != operationUnknown {
		t.Fatalf("nothing covers the ID: %+v", r)
	}
	supersededScanBytes = old
	forget()
	want("read back again", 3)
	l.want("a new operation", l.op(newUUIDv7(), "PUT", "log", []byte("x"), nil), 200, operationApplied)

	// The bound: dropping raises the floor to just after what was dropped.
	var b supersededRoots
	now := time.Now().UnixMilli()
	for i := range supersededMax + 3 {
		var tail [8]byte
		binary.BigEndian.PutUint64(tail[:], 1<<63|uint64(i))
		b.add(&objectEntry{manifestUUID: operationUUID(tail, operationRoot, now-int64(supersededMax)+int64(i)), etag: "x-1", size: int64(i)})
	}
	if len(b.order) != supersededMax || len(b.index) != supersededMax || b.floor != now-int64(supersededMax)+3 {
		t.Fatalf("%d held, %d indexed, floor %d", len(b.order), len(b.index), b.floor-now)
	}
	var tail [8]byte
	binary.BigEndian.PutUint64(tail[:], 1<<63|3)
	if r, _ := b.find(tail, now); r == nil || r.size != 3 || r.etagText() != "x-1" {
		t.Fatalf("%+v", r)
	}
	binary.BigEndian.PutUint64(tail[:], 1<<63|2)
	if r, known := b.find(tail, b.floor-1); r != nil || known {
		t.Fatal("a dropped root is not reported as unknown")
	}
}

// TestDF146HelperProcess is the child of TestDF146Killed: a server process killed at a publication point.
func TestDF146HelperProcess(t *testing.T) {
	dir := os.Getenv("DF146_HELPER_DIR")
	if dir == "" {
		return
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	l := &df146Lab{newDF143Lab(t, s), dir}
	point := os.Getenv("DF146_HELPER_POINT")
	testHook = func(p string) {
		if p == point {
			syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
	}
	df146Killed[os.Getenv("DF146_HELPER_OP")](l, os.Getenv("DF146_HELPER_ID"))
}

var df146Killed = map[string]func(l *df146Lab, id string) df146Reply{
	"put": func(l *df146Lab, id string) df146Reply { return l.op(id, "PUT", "k", []byte("new"), nil) },
	"append": func(l *df146Lab, id string) df146Reply {
		return l.op(id, "PUT", "k", []byte("+"), map[string]string{appendOffsetHeader: "4"})
	},
	"delete": func(l *df146Lab, id string) df146Reply { return l.op(id, "DELETE", "k", nil, nil) },
}

// A process killed before the journal write leaves an operation that runs once; killed after it, a receipt.
// The object changes hands before the retry, and the retry is answered from the store alone.
func TestDF146Killed(t *testing.T) {
	for name, send := range df146Killed {
		for _, point := range []string{hookAfterManifestPublished, hookAfterJournalWriteBeforeSync, hookAfterJournalSync} {
			if name == "delete" && point == hookAfterManifestPublished {
				continue // it publishes none
			}
			t.Run(name+"/"+point, func(t *testing.T) {
				t.Parallel()
				l := newDF146Lab(t)
				l.must("PUT", "k", []byte("base"), nil)
				l.ts.Close()
				l.srv.store.Close()
				id := newUUIDv7()
				cmd := exec.Command(os.Args[0], "-test.run=^TestDF146HelperProcess$")
				cmd.Env = append(os.Environ(), "DF146_HELPER_DIR="+l.dir, "DF146_HELPER_POINT="+point, "DF146_HELPER_OP="+name, "DF146_HELPER_ID="+id)
				out, err := cmd.CombinedOutput()
				var ee *exec.ExitError
				if !errors.As(err, &ee) || !ee.Sys().(syscall.WaitStatus).Signaled() {
					t.Fatalf("child was not killed: %v\n%s", err, out)
				}
				s, err := OpenStore(l.dir)
				if err != nil {
					t.Fatal(err)
				}
				l.df143Lab = newDF143Lab(t, s)
				first, code := operationApplied, map[string]int{"put": 200, "append": 200, "delete": 204}[name]
				state := l.status("k", id, "").State
				if state == operationApplied {
					first = operationReplayed
					l.must("PUT", "k", []byte("somebody else"), nil)
				}
				if point != hookAfterJournalWriteBeforeSync && (state == operationApplied) != (point == hookAfterJournalSync) {
					t.Fatalf("killed at %s: %s", point, state)
				}
				l.want("retry", send(l, id), code, first)
				if first == operationApplied {
					l.must("PUT", "k", []byte("somebody else"), nil)
				}
				l.want("second retry", send(l, id), code, operationReplayed)
				if got := l.get("k"); string(got) != "somebody else" {
					t.Fatalf("a retry changed the object: %q", got)
				}
				if vr, err := s.Verify(true); err != nil || !vr.OK() {
					t.Fatalf("verify -deep: %v %+v", err, vr)
				}
			})
		}
	}
}

// df146Lossy serves requests and loses the replies that lose names, by method and path.
type df146Lossy struct {
	h    http.Handler
	mu   sync.Mutex
	lose func(r *http.Request) bool
	sent map[string]int
}

func (f *df146Lossy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, r)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent[r.URL.Path]++
	if f.lose != nil && f.lose(r) {
		panic(http.ErrAbortHandler)
	}
	for k, v := range rec.Header() {
		w.Header()[k] = v
	}
	w.WriteHeader(rec.Code)
	if r.Method != http.MethodHead {
		w.Write(rec.Body.Bytes())
	}
}

func (f *df146Lossy) set(lose func(r *http.Request) bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lose, f.sent = lose, map[string]int{}
}

// The ordinary clients against a server that keeps receipts: a sync whose replies were lost ends with the
// outcome of its commit even when somebody overwrote the object in between; one that never got an answer is
// settled by a later run with the same ID; an append stream is resumed by a new process.
func TestDF146Clients(t *testing.T) {
	df124FastRetry(t)
	_, srv, creds, region := newSyncTestServer(t)
	s := srv.store
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	f := &df146Lossy{h: srv}
	f.set(nil)
	ts := httptest.NewServer(f)
	defer ts.Close()
	file := filepath.Join(t.TempDir(), "file")
	mine := bytes.Repeat([]byte("my version of the file\n"), 5000)
	if err := os.WriteFile(file, mine, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cfg := syncClientConfig{LocalPath: file, Endpoint: ts.URL, Bucket: "b", Key: "k", Creds: creds, Region: region, HTTPClient: ts.Client(), Out: &out}
	other := func() {
		if _, err := s.PutObject("b", "k", []byte("somebody else"), "x/other", nil); err != nil {
			t.Error(err)
		}
	}
	versions := func(key string) int {
		rows, err := s.histFind("b", key)
		if err != nil {
			t.Fatal(err)
		}
		return len(rows)
	}
	other()
	n := 0
	f.set(func(r *http.Request) bool { // the first reply is lost, and the object overwritten before the resend
		if r.URL.Path != zeros3SyncCommitPath {
			return false
		}
		if n++; n == 1 {
			other()
		}
		return n == 1
	})
	if _, err := syncFile(cfg); err != nil {
		t.Fatalf("one lost reply: %v", err)
	}
	if _, got, _ := s.GetObject("b", "k"); f.sent[zeros3SyncCommitPath] != 2 || versions("k") != 2 || string(got) != "somebody else" {
		t.Fatalf("%d commits sent, %d versions, object %q", f.sent[zeros3SyncCommitPath], versions("k"), got)
	}

	f.set(func(r *http.Request) bool {
		return r.URL.Path == zeros3SyncCommitPath || r.URL.Path == zeros3SyncObjectPath
	})
	cfg.OperationID = newUUIDv7()
	if _, err := syncFile(cfg); !errors.Is(err, errSyncCommitUnknown) || !strings.Contains(err.Error(), cfg.OperationID) {
		t.Fatalf("no reply at all: %v", err)
	}
	other()
	f.set(nil)
	out.Reset()
	if _, err := syncFile(cfg); err != nil || !strings.Contains(out.String(), "was applied before") || versions("k") != 4 {
		t.Fatalf("the next run: %v, %d versions\n%s", err, versions("k"), out.String())
	}
	if err := os.WriteFile(file, append(mine, '!'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := syncFile(cfg); err == nil || !strings.Contains(err.Error(), "IdempotencyParameterMismatch") {
		t.Fatalf("another file under the same ID: %v", err)
	}

	// An append of five batches loses its process after the third is applied but not acknowledged.
	acfg := cfg
	acfg.Key, acfg.OperationID = "log", newUUIDv7()
	if _, err := s.PutObject("b", "log", []byte("before\n"), "", nil); err != nil {
		t.Fatal(err)
	}
	run := func(lose int) (*appendClient, error) {
		n := 0
		f.set(func(r *http.Request) bool {
			if r.URL.Path != zeros3AppendPath {
				return false
			}
			n++
			return lose > 0 && n >= lose
		})
		c, err := newAppendClient(t.Context(), acfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.resume(t.Context(), 8); err != nil {
			return c, err
		}
		for i := range 5 {
			if err := c.append(t.Context(), []byte(fmt.Sprintf("batch %d\n", i))); err != nil {
				return c, err
			}
		}
		return c, nil
	}
	if _, err := run(3); err == nil || !strings.Contains(err.Error(), "outcome unknown") {
		t.Fatalf("first run: %v", err)
	}
	c, err := run(0)
	if err != nil || c.replayed != 3 {
		t.Fatalf("second run: %v, %d replayed", err, c.replayed)
	}
	const want = "before\nbatch 0\nbatch 1\nbatch 2\nbatch 3\nbatch 4\n"
	if _, got, _ := s.GetObject("b", "log"); string(got) != want {
		t.Fatalf("log holds %q", got)
	}
	// Somebody overwrites the log: a third run still finds all it did, and a new batch is refused.
	if _, err := s.PutObject("b", "log", []byte("rotated\n"), "", nil); err != nil {
		t.Fatal(err)
	}
	if c, err = run(0); err != nil || c.replayed != 5 {
		t.Fatalf("third run: %v, %d replayed", err, c.replayed)
	}
	if err := c.append(t.Context(), []byte("batch 5\n")); err == nil || !strings.Contains(err.Error(), "was not applied") {
		t.Fatalf("append to a replaced object: %v", err)
	}
	if _, got, _ := s.GetObject("b", "log"); string(got) != "rotated\n" {
		t.Fatalf("log holds %q", got)
	}

	// A server that does not announce receipts is sent nothing.
	old := httptest.NewServer(&df143Flaky{h: srv, noOps: true})
	defer old.Close()
	cfg.Endpoint, acfg.Endpoint = old.URL, old.URL
	if _, err := syncFile(cfg); !errors.Is(err, errNoOperations) {
		t.Fatalf("sync to an older server: %v", err)
	}
	if _, err := newAppendClient(t.Context(), acfg); !errors.Is(err, errNoOperations) {
		t.Fatalf("append to an older server: %v", err)
	}
}

// Receipts move with the store: an operation applied before a handoff is found by the new owner.
func TestDF146AcrossHandoff(t *testing.T) {
	l := newDF146Lab(t)
	id, ap := newUUIDv7(), newUUIDv7()
	l.want("put", l.op(id, "PUT", "k", []byte("mine"), nil), 200, operationApplied)
	l.want("append", l.op(ap, "PUT", "k", []byte("+1"), map[string]string{appendOffsetHeader: "4"}), 200, operationApplied)
	l.must("PUT", "k", []byte("+2"), map[string]string{appendOffsetHeader: "6"})
	l.ts.Close()
	l.srv.store.Close()
	dst := filepath.Join(t.TempDir(), "dst")
	df142Move(t, l.dir, dst)
	s, err := OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	l.df143Lab, l.dir = newDF143Lab(t, s), dst
	l.want("put", l.op(id, "PUT", "k", []byte("mine"), nil), 200, operationReplayed)
	l.want("append", l.op(ap, "PUT", "k", []byte("+1"), map[string]string{appendOffsetHeader: "4"}), 200, operationReplayed)
	if got := l.get("k"); string(got) != "mine+1+2" {
		t.Fatalf("%q", got)
	}
}

// The end of a journal is read from the first whole frame after any byte, also when a key holds the magic.
func TestDF146JournalFrameFrom(t *testing.T) {
	l := newDF146Lab(t)
	for i := range 12 {
		l.must("PUT", fmt.Sprintf("k%s%d%s", strings.Repeat("x", i*37%90), i, journalMagic), []byte("v"), nil)
	}
	j := l.srv.store.journal
	end := j.end.Load()
	type frame struct {
		off int64
		seq uint64
	}
	var frames []frame
	off := int64(0)
	if _, _, err := scanJournalRange(j.log, 0, end, 0, false, func(rec journalRecord) error {
		frames = append(frames, frame{off, rec.seq})
		off += int64(journalHeaderSize + len(rec.payload) + 4)
		return nil
	}); err != nil || off != end || len(frames) < 13 {
		t.Fatalf("%d frames, %d of %d bytes: %v", len(frames), off, end, err)
	}
	for from := range end + 1 {
		i, _ := slices.BinarySearchFunc(frames, from, func(f frame, at int64) int { return cmp.Compare(f.off, at) })
		at, seq, ok := journalFrameFrom(j.log, from, end)
		if ok != (i < len(frames)) || ok && (at != frames[i].off || seq != frames[i].seq) {
			t.Fatalf("from %d: frame %d at %d, %v", from, seq, at, ok)
		}
	}
}
