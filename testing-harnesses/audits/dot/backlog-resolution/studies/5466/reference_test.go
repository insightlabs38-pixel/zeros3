package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNativeOfflineCaptureSeries5466(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5466"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type raw struct {
		Project string
		V       int64
	}
	var records []raw
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x raw
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		records = append(records, x)
	}
	if e = sc.Err(); e != nil || len(records) != 21559 {
		t.Fatal("source", len(records), e)
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	roots := make([]*RecordsRoot, 2)
	op := func(id, at int, kind string) json.RawMessage {
		x := records[at]
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": id, "project": x.Project, "v": x.V}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for k := range roots {
		r, e := s.TypedCreate(&schema, fmt.Sprintf("capture-history-%d", k))
		if e != nil {
			t.Fatal(e)
		}
		roots[k] = r
		for i := 0; i < 4096; i += 256 {
			q := &TypedBatch{}
			for j := i; j < i+256; j++ {
				q.Raw = append(q.Raw, op(j, k*4096+j, "insert"))
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
		}
	}
	ctx := context.Background()
	series := newUUIDv7()
	var caps []*CaptureResult
	members := []CaptureMember{{Name: "a", Kind: "records", ID: roots[0].ID}, {Name: "b", Kind: "records", ID: roots[1].ID}}
	for epoch := 0; epoch < 6; epoch++ {
		if epoch == 2 || epoch == 4 {
			q := TransactionRequest{Version: transactionVersionAPI}
			for k, r := range roots {
				head, e := s.RecordsRootAt(r.ID, 0)
				if e != nil {
					t.Fatal(e)
				}
				b := &TypedBatch{}
				for j := 0; j < 32; j++ {
					id := j + (epoch-2)*64
					b.Raw = append(b.Raw, op(id, 8192+k*2048+epoch*64+j, "put"))
				}
				q.Roots = append(q.Roots, TransactionRoot{Records: r.ID, Expect: head.Gen, Typed: b})
			}
			if _, e = s.Transact(ctx, q); e != nil {
				t.Fatal("atomic mutation", e)
			}
		}
		req := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), New: epoch == 0, Name: "history-query", Members: members}
		cap, e := s.CaptureTake(req, nil)
		if e != nil {
			t.Fatal("capture", epoch, e)
		}
		if cap.Generation != uint64(epoch+1) || len(cap.Members) != 2 {
			t.Fatal("capture generation", cap.Generation)
		}
		caps = append(caps, cap)
	}
	gens, e := s.FileTreeGenerations(series)
	if e != nil || len(gens) != len(caps) {
		t.Fatal("series generations", gens, e)
	}
	slices.Sort(gens)

	const q = "select a.project,count(*) n,sum(a.v+b.v) total from a join b using(id) group by a.project order by a.project"
	var cuts []SQLSeriesCut
	expected := map[uint64][][]byte{}
	var count int64
	for _, c := range caps {
		cuts = append(cuts, SQLSeriesCut{c.Generation, c.Commitment})
		from := map[string]SQLFrom{}
		for _, m := range c.Members {
			from[m.Name] = SQLFrom{Records: m.ID, Generation: m.Generation, Commitment: m.Commitment}
		}
		_, w, e := ordinary5418(ctx, s, &SQLRequest{Version: sqlVersion, SQL: q, From: from})
		if e != nil {
			t.Fatal(e)
		}
		expected[c.Generation] = w
		count += int64(len(w))
	}
	h, e := s.CaptureHistory(series)
	if e != nil {
		t.Fatal(e)
	}
	manifest, _ := json.Marshal(h)
	arr, _ := json.Marshal(cuts)
	mf := filepath.Join(t.TempDir(), "history.json")
	if e = os.WriteFile(mf, manifest, 0600); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	call := func(args []string, input string) ([]byte, error) {
		var out, stderr bytes.Buffer
		e := sqlCommand(args, strings.NewReader(input), &out, &stderr)
		return out.Bytes(), e
	}
	validate := func(name string, b []byte, complete bool, num int) {
		t.Helper()
		sc := bufio.NewScanner(bytes.NewReader(b))
		sc.Buffer(make([]byte, 65536), 1<<20)
		heads, ends, finished := 0, 0, 0
		var current uint64
		got := map[uint64][][]byte{}
		for sc.Scan() {
			var m struct {
				Head       *SQLSeriesHead
				Generation uint64
				Row        json.RawMessage
				End        *SQLEnd
				Complete   *SQLSeriesEnd
			}
			if e := json.Unmarshal(sc.Bytes(), &m); e != nil {
				t.Fatal(name, e, string(sc.Bytes()))
			}
			switch {
			case m.Head != nil:
				if current != 0 || heads >= num || m.Head.Capture != cuts[heads] || !m.Head.Created.Equal(caps[heads].Created) {
					t.Fatal("head", name, heads, m.Head)
				}
				current = m.Head.Capture.Generation
				heads++
			case m.Row != nil:
				if current == 0 || m.Generation != current {
					t.Fatal("row cut", name, m.Generation, current)
				}
				got[current] = append(got[current], bytes.Clone(m.Row))
			case m.End != nil:
				if current == 0 || m.Generation != current || !equal5418(got[current], expected[current]) || m.End.Rows != int64(len(expected[current])) {
					t.Fatal("cut receipt", name, current)
				}
				ends++
				current = 0
			case m.Complete != nil:
				if !complete || current != 0 || m.Complete.Completed != num || m.Complete.Rows != count {
					t.Fatal("whole receipt", name, m.Complete)
				}
				finished++
			default:
				t.Fatal("unknown stream item", name, string(sc.Bytes()))
			}
		}
		if e := sc.Err(); e != nil || heads != num || ends != num || current != 0 || finished != b2i(complete) {
			t.Fatal("stream identity", name, heads, ends, finished, e)
		}
		t.Logf("%s exact cuts%d complete%t", name, num, complete)
	}
	for _, arm := range []struct {
		name, file, input string
		window            int
	}{{"all", "all", "", 2}, {"history-object", mf, "", 6}, {"stdin-array", "-", string(arr), 3}} {
		b, e := call([]string{"-store", db, "-capture", series, "-series", arm.file, "-series-window", fmt.Sprint(arm.window), "-format", "history", q}, arm.input)
		if e != nil {
			t.Fatal(arm.name, e, string(b))
		}
		validate(arm.name, b, true, 6)
	}
	// Ordinary CLI remains exactly the same arrays path for one capture.
	b, e := call([]string{"-store", db, "-capture", series + "@1", "-format", "arrays", q}, "")
	if e != nil {
		t.Fatal(e)
	}
	rows := bytes.Split(bytes.TrimSpace(b), []byte{'\n'})
	if !equal5418(rows, expected[1]) {
		t.Fatal("ordinary CLI parity")
	}
	bad := slices.Clone(cuts)
	bad[5].Commitment = cuts[0].Commitment
	wire, _ := json.Marshal(bad)
	b, e = call([]string{"-store", db, "-capture", series, "-series", "-", "-series-window", "2", q}, string(wire))
	if e == nil {
		t.Fatal("bad final commitment")
	}
	validate("partial-prefix", b, false, 4)
	for _, bad := range []string{string(arr) + "{}", `{"series":"another","generations":[]}`, `{"series":"` + series + `","series":"` + series + `","generations":[]}`, "[]"} {
		b, e = call([]string{"-store", db, "-capture", series, "-series", "-", q}, bad)
		if e == nil || len(b) != 0 {
			t.Fatal("invalid cut list", bad, e, string(b))
		}
	}
	for _, extra := range [][]string{{"-format", "csv"}, {"-into", "new"}, {"-from", "a=" + roots[0].ID}, {"-cut", cuts[0].Commitment}, {"-series-window", "65"}} {
		args := append([]string{"-store", db, "-capture", series, "-series", "all"}, extra...)
		args = append(args, q)
		b, e = call(args, "")
		if e == nil || len(b) != 0 {
			t.Fatal("invalid CLI combination", extra, e, string(b))
		}
	}
	t.Log("ordinary CLI, malformed/partial exact cut receipts and incompatible flags checked")
}
