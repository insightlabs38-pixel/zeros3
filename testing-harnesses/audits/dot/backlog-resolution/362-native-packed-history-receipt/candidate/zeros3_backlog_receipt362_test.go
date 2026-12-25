package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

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
func (s *Store) stockFindReceipt362(op *operation, off int64) (rec *operationReceipt, known bool, err error) {
	since := op.ms - operationSkew.Milliseconds() // no attempt committed before this
	s.mu.Lock()
	cur, err := s.objFind(op.bucket, op.key)
	var rows []*historyVersionEntry
	if err == nil {
		rows, err = s.histFind(op.bucket, op.key)
	}
	s.mu.Unlock()
	if err != nil {
		return nil, false, err
	}
	if cur != nil && strings.HasSuffix(cur.manifestUUID, op.suffix) {
		return &operationReceipt{uuid: cur.manifestUUID, etag: cur.etag, contentType: cur.contentType, size: cur.size,
			manSHA: cur.manifestSHA256, retained: true}, true, nil
	}
	held, chain := s.receiptTails.look(nsKey(op.bucket, op.key), rows, op.tail)
	for _, e := range slices.Backward(rows) {
		if !held {
			break
		}
		put := strings.HasSuffix(e.manifestUUID, op.suffix)
		if !put && !strings.HasSuffix(e.versionID, op.suffix) {
			continue
		}
		r := &operationReceipt{uuid: e.manifestUUID, etag: e.etag, contentType: e.contentType, size: e.size,
			manSHA: e.manifestSHA256, retained: true, deleted: !put}
		if r.deleted {
			r.uuid = e.versionID
		}
		return r, true, nil
	}
	// The key holds no receipt. One may have been replaced by an append: then what took its place is
	// marked. (Not at the present end of an object that only grew: the append would have made it longer.)
	grows := off >= 0 && (cur == nil && off == 0 || cur != nil && off == cur.size)
	if cur != nil && !grows {
		if k := operationMarked(cur.manifestUUID, since); k == operationChain || k == operationLink {
			chain = since
		}
	}
	if chain < since {
		return nil, true, nil
	}
	old, known := s.superseded.find(op.tail, since)
	if old == nil && !known {
		old, known = s.scanSuperseded(op.tail, since)
	}
	if old == nil {
		return nil, known, nil
	}
	return &operationReceipt{uuid: string(nsAppendUUID(nil, old.uuid[:])), etag: old.etagText(), contentType: old.contentType, size: old.size}, true, nil
}

func TestBacklogReceipt362Native(t *testing.T) {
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
		curID := newUUIDv7()
		if _, e = r356Put(s, key, raw[:333], curID); e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 128; i++ {
			if i%4 == 0 {
				queries[key] = append(queries[key], newUUIDv7())
			} else {
				queries[key] = append(queries[key], ids[(i*37)%len(ids)])
			}
		}
		queries[key] = append(queries[key], curID)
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
		for _, phase := range []string{"persisted", "mutable"} {
			if phase == "mutable" {
				id := newUUIDv7()
				if _, e = r356Put(s, key, raw[333:666], id); e != nil {
					t.Fatal(e)
				}
				op, e := s.newOperation("b", key, "", id)
				if e != nil {
					t.Fatal(e)
				}
				ops = append(ops, op)
			}
			s.mu.Lock()
			_, _, disk, e := s.histSourceCK(nsKey("b", key))
			s.mu.Unlock()
			if e != nil || disk != (phase == "persisted") {
				t.Fatal("native path", phase, disk, e)
			}
			type result struct {
				r     *operationReceipt
				known bool
			}
			want := make([]result, len(ops))
			var hits, deleted int
			for i, op := range ops {
				r, k, e := s.stockFindReceipt362(op, -1)
				if e != nil {
					t.Fatal(e)
				}
				want[i] = result{r, k}
				if r != nil {
					hits++
					if r.deleted {
						deleted++
					}
				}
			}
			for rot := 0; rot < 4; rot++ {
				for a := 0; a < 2; a++ {
					fast := (rot+a)%2 == 1
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at := time.Now()
					for i, op := range ops {
						var r *operationReceipt
						var k bool
						if fast {
							r, k, e = s.findReceipt(op, -1)
						} else {
							r, k, e = s.stockFindReceipt362(op, -1)
						}
						if e != nil || !reflect.DeepEqual(result{r, k}, want[i]) {
							t.Fatal("exact real receipt/known", width, phase, i, e)
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&after)
					t.Logf("actual_history=%d phase=%s rot=%d native=%v queries=%d hits=%d deletes=%d wall=%s alloc=%d", width, phase, rot, fast, len(ops), hits, deleted, wall, after.TotalAlloc-before.TotalAlloc)
				}
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}

// Native compact history encoder/decoder differential for short membership
// boundary and legitimate legacy text/timestamp rows. Entire row validation
// is retained even when a previous entry already matches.
func TestBacklogReceipt362Framing(t *testing.T) {
	for _, count := range []int{1, 31, 32, 128} {
		var rows []*historyVersionEntry
		var ops []*operation
		for i := 0; i < count; i++ {
			tail := [8]byte{0x80, byte(i), byte(i >> 8), 2, 3, 4, 5, 6}
			op := &operation{tail: tail, suffix: operationUUID(tail, operationRoot, 0)[19:]}
			ops = append(ops, op)
			u := operationUUID(tail, operationRoot, time.Now().UnixMilli())
			v := &historyVersionEntry{manifestUUID: u, versionID: u, etag: "abc", size: int64(i + 1), seq: uint64(i + 1), reason: "overwritten", contentType: "application/octet-stream", archivedAt: time.Unix(int64(i+1), 123).UTC()}
			if i%4 == 1 {
				v.versionID = operationUUID(tail, operationChain, time.Now().UnixMilli())
				v.manifestUUID = newUUIDv7()
				v.archivedAt = v.archivedAt.In(time.FixedZone("offset", 3600))
			}
			if i%4 == 2 {
				v.manifestUUID = fmt.Sprintf("legacy-manifest-%d", i)
				v.versionID = fmt.Sprintf("legacy-version-%d", i)
			}
			rows = append(rows, v)
		}
		d := newNSDict(nil)
		raw, e := d.appendHistory(nil, rows)
		if e != nil {
			t.Fatal(e)
		}
		g := &nsGen{strs: d.strs}
		decoded, e := g.decodeHistory(raw)
		if e != nil {
			t.Fatal(e)
		}
		var tails receiptTails
		for _, op := range ops {
			held, chain := tails.look("fixture", decoded, op.tail)
			var want *historyVersionEntry
			if held {
				for _, v := range slices.Backward(decoded) {
					if strings.HasSuffix(v.manifestUUID, op.suffix) || strings.HasSuffix(v.versionID, op.suffix) {
						want = v
						break
					}
				}
			}
			got, actualChain, e := g.decodeReceiptHistory(raw, op)
			if e != nil || actualChain != chain || !reflect.DeepEqual(got, want) {
				t.Fatal("native history row exact", count, e)
			}
		}
		if _, e = g.decodeHistory(raw[:len(raw)-1]); e == nil {
			t.Fatal("native framing control")
		}
		if _, _, e = g.decodeReceiptHistory(raw[:len(raw)-1], ops[0]); e == nil {
			t.Fatal("complete framing must still be validated")
		}
	}
}
