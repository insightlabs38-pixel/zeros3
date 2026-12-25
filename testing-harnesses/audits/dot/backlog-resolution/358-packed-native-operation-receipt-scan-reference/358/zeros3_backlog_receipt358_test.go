package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Test-only persisted-history scanner. Preserve full native framing
// validation and exact latest matching row; no authority or receipt changes.
func r356Scan(g *nsGen, payload []byte, op *operation) (*historyVersionEntry, int64, error) {
	r := nsReader{b: payload, strs: g.strs}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return nil, 0, errNSCorrupt
	}
	var seq uint64
	var match nsHistoryPointMatch
	var chain int64
	held := n < receiptTailsMin
	var mb, vb [36]byte
	for range n {
		start, prior := r.b, seq
		fl := r.take(1)
		if r.err != nil {
			return nil, 0, r.err
		}
		flags := fl[0]
		seq += r.uv()
		if flags&nsFlagUTC != 0 {
			r.uv()
			r.uv()
		} else {
			var t time.Time
			if e := t.UnmarshalBinary(r.lenBytes()); e != nil {
				return nil, 0, e
			}
		}
		r.skipRef()
		r.skipRef()
		r.take(32)
		if int64(r.uv()) < 0 {
			r.fail()
		}
		var man, ver []byte
		if flags&nsFlagUUID != 0 {
			u := r.take(16)
			if r.err != nil {
				return nil, 0, r.err
			}
			man = nsAppendUUID(mb[:0], u)
		} else {
			man = r.lenBytes()
		}
		if flags&nsFlagETag != 0 {
			r.take(16)
		} else {
			r.lenBytes()
		}
		ver = man
		if flags&nsFlagVersionID != 0 {
			if flags&nsFlagIDUUID != 0 {
				u := r.take(16)
				if r.err != nil {
					return nil, 0, r.err
				}
				ver = nsAppendUUID(vb[:0], u)
			} else {
				ver = r.lenBytes()
			}
		}
		if r.err != nil {
			return nil, 0, r.err
		}
		for i, id := range [][]byte{man, ver} {
			u, _ := nsParseUUID(string(id))
			k, ms := operationKind(u)
			if i == 0 && k > operationRoot {
				chain = max(chain, ms)
			}
			if (k == operationRoot || k == operationChain) && [8]byte(u[8:]) == op.tail {
				held = true
			}
		}
		if bytes.HasSuffix(man, []byte(op.suffix)) || bytes.HasSuffix(ver, []byte(op.suffix)) {
			match = nsHistoryPointMatch{raw: start[:len(start)-len(r.b)], priorSeq: prior}
		}
	}
	if len(r.b) != 0 {
		return nil, 0, errNSCorrupt
	}
	if !held || match.raw == nil {
		return nil, chain, nil
	}
	b := make([]byte, 1, 1+len(match.raw))
	b[0] = 1
	rows, e := g.decodeHistory(append(b, match.raw...))
	if e != nil {
		return nil, 0, e
	}
	rows[0].seq += match.priorSeq
	return rows[0], chain, nil
}
func r358Identity(r *nsReader, packed bool, op *operation) (u [16]byte, same bool) {
	if packed {
		b := r.take(16)
		if r.err != nil {
			return u, false
		}
		u = [16]byte(b)
		return u, [8]byte(u[8:]) == op.tail
	}
	b := r.lenBytes()
	u, _ = nsParseUUID(string(b))
	return u, bytes.HasSuffix(b, []byte(op.suffix))
}
func r358Scan(g *nsGen, payload []byte, op *operation) (*historyVersionEntry, int64, error) {
	r := nsReader{b: payload, strs: g.strs}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return nil, 0, errNSCorrupt
	}
	var seq uint64
	var match nsHistoryPointMatch
	var chain int64
	held := n < receiptTailsMin
	for range n {
		start, prior := r.b, seq
		fl := r.take(1)
		if r.err != nil {
			return nil, 0, r.err
		}
		flags := fl[0]
		seq += r.uv()
		if flags&nsFlagUTC != 0 {
			r.uv()
			r.uv()
		} else {
			var t time.Time
			if e := t.UnmarshalBinary(r.lenBytes()); e != nil {
				return nil, 0, e
			}
		}
		r.skipRef()
		r.skipRef()
		r.take(32)
		if int64(r.uv()) < 0 {
			r.fail()
		}
		// Packed UUIDs have a canonical text rendering, so the final
		// eight raw bytes are exactly the canonical suffix identity.
		// Legacy text still follows exact native textual suffix comparison.
		u, same := r358Identity(&r, flags&nsFlagUUID != 0, op)
		if flags&nsFlagETag != 0 {
			r.take(16)
		} else {
			r.lenBytes()
		}
		k, ms := operationKind(u)
		if k > operationRoot {
			chain = max(chain, ms)
		}
		if (k == operationRoot || k == operationChain) && [8]byte(u[8:]) == op.tail {
			held = true
		}
		if flags&nsFlagVersionID != 0 {
			v, hit := r358Identity(&r, flags&nsFlagIDUUID != 0, op)
			same = same || hit
			k, _ := operationKind(v)
			if (k == operationRoot || k == operationChain) && [8]byte(v[8:]) == op.tail {
				held = true
			}
		}
		if r.err != nil {
			return nil, 0, r.err
		}
		if same {
			match = nsHistoryPointMatch{raw: start[:len(start)-len(r.b)], priorSeq: prior}
		}
	}
	if len(r.b) != 0 {
		return nil, 0, errNSCorrupt
	}
	if !held || match.raw == nil {
		return nil, chain, nil
	}
	b := make([]byte, 1, 1+len(match.raw))
	b[0] = 1
	rows, e := g.decodeHistory(append(b, match.raw...))
	if e != nil {
		return nil, 0, e
	}
	rows[0].seq += match.priorSeq
	return rows[0], chain, nil
}
func r356Put(s *Store, key string, body []byte, id string) (*objectEntry, error) {
	defer s.beginOp()()
	var op *operation
	if id != "" {
		var e error
		op, e = s.newOperation("b", key, "", id)
		if e != nil {
			return nil, e
		}
		defer op.end()
		rec, e := op.begin(-1)
		if e != nil || rec != nil {
			return nil, fmt.Errorf("new native operation %v %v", rec, e)
		}
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
	if e != nil {
		return nil, e
	}
	ent, e := s.commitIngestedOp("b", key, ing, "application/octet-stream", nil, putCondition{}, op)
	if e == nil {
		op.done(true)
	}
	return ent, e
}
func r356Stock(s *Store, key string, op *operation) (*historyVersionEntry, int64, error) {
	s.mu.Lock()
	rows, e := s.histFind("b", key)
	s.mu.Unlock()
	if e != nil {
		return nil, 0, e
	}
	held, chain := s.receiptTails.look(nsKey("b", key), rows, op.tail)
	if held {
		for i := len(rows) - 1; i >= 0; i-- {
			v := rows[i]
			if strings.HasSuffix(v.manifestUUID, op.suffix) || strings.HasSuffix(v.versionID, op.suffix) {
				return v, chain, nil
			}
		}
	}
	return nil, chain, nil
}
func r356Reference(s *Store, key string, op *operation, packed bool) (*historyVersionEntry, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, payload, disk, e := s.histSourceCK(nsKey("b", key))
	if e != nil || !disk {
		return nil, 0, fmt.Errorf("expected real persisted historical row: %v", e)
	}
	if packed {
		return r358Scan(s.ns.hist.g, payload, op)
	}
	return r356Scan(s.ns.hist.g, payload, op)
}
func TestBacklogReceipt358(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	queries := map[string][]string{}
	for _, width := range []int{128, 2048} {
		key := fmt.Sprintf("history/%d", width)
		var ids []string
		for i := 0; i < width; i++ {
			id := ""
			if i%4 != 0 {
				id = newUUIDv7()
				ids = append(ids, id)
			}
			p := i * 7919 % (len(raw) - 512)
			if _, e = r356Put(s, key, raw[p:p+256+i%256], id); e != nil {
				t.Fatal(e)
			}
			if i%64 == 17 {
				d := newUUIDv7()
				op, e := s.newOperation("b", key, "", d)
				if e != nil {
					t.Fatal(e)
				}
				rec, e := op.begin(-1)
				if e != nil || rec != nil {
					t.Fatal(e)
				}
				changed, e := s.deleteObject("b", key, op)
				op.done(changed)
				op.end()
				if e != nil || !changed {
					t.Fatal("native delete", e)
				}
				ids = append(ids, d)
			}
		}
		// Current ordinary root disambiguates all retained operations.
		if _, e = r356Put(s, key, raw[:333], ""); e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 128; i++ {
			if i%4 == 0 {
				queries[key] = append(queries[key], newUUIDv7())
			} else {
				queries[key] = append(queries[key], ids[(i*37)%len(ids)])
			}
		}
	}
	if e = s.nsPublishNow(0); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, width := range []int{128, 2048} {
		key := fmt.Sprintf("history/%d", width)
		var ops []*operation
		for _, id := range queries[key] {
			op, e := s.newOperation("b", key, "", id)
			if e != nil {
				t.Fatal(e)
			}
			ops = append(ops, op)
		}
		want := make([]*historyVersionEntry, len(ops))
		chains := make([]int64, len(ops))
		var hit, deleted int
		for i, op := range ops {
			want[i], chains[i], e = r356Stock(s, key, op)
			if e != nil {
				t.Fatal(e)
			}
			rec, known, e := s.findReceipt(op, -1)
			if e != nil || !known || (rec == nil) != (want[i] == nil) {
				t.Fatal("actual native receipt", e, known)
			}
			if rec != nil {
				hit++
				if rec.deleted {
					deleted++
				}
				if rec.size != want[i].size || rec.etag != want[i].etag {
					t.Fatal("exact native receipt fields")
				}
			}
		}
		for rot := 0; rot < 6; rot++ {
			for a := 0; a < 3; a++ {
				variant := (rot + a) % 3
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				for i, op := range ops {
					var got *historyVersionEntry
					var chain int64
					var e error
					if variant != 0 {
						got, chain, e = r356Reference(s, key, op, variant == 2)
					} else {
						got, chain, e = r356Stock(s, key, op)
					}
					if e != nil || chain != chains[i] || !reflect.DeepEqual(got, want[i]) {
						t.Fatal("exact retained receipt row", i, e, chain, chains[i])
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&after)
				t.Logf("native_history=%d rot=%d variant=%d queries=%d hits=%d deleted=%d wall=%s alloc=%d", width, rot, variant, len(ops), hit, deleted, wall, after.TotalAlloc-before.TotalAlloc)
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
