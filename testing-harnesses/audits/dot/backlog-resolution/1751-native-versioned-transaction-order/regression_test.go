package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"testing"
	"time"
)

func TestBacklogNativeVersionedTxnRawOrdering1751(t *testing.T) {
	instant := time.Now().UTC()
	a, b := newUUIDv7(), newUUIDv7()
	mk := func(id, typ string) journalArchivedVersionPayload {
		return journalArchivedVersionPayload{VersionID: id, ManifestUUID: id, ContentType: typ, ManifestSHA256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", ETag: "d41d8cd98f00b204e9800998ecf8427e", ArchivedAt: instant, Reason: historyReasonDeleted}
	}
	row := func(x journalArchivedVersionPayload) []byte {
		v, e := json.Marshal(journalDeleteObjectPayloadV2{Bucket: "local", Key: "k", Archived: x})
		if e != nil {
			t.Fatal(e)
		}
		return append(binary.AppendUvarint([]byte{transactionRowRaw, recordTypeDeleteObjectRootV2}, uint64(len(v))), v...)
	}
	old, mark := row(mk(a, "application/octet-stream")), row(mk(b, versionMarkerType))
	txn, _ := nsParseUUID(newUUIDv7())
	for _, split := range []bool{false, true} {
		w := transactionWriter{head: transactionHead{txn: txn, sec: instant.Unix(), nano: int64(instant.Nanosecond())}}
		if split {
			w.bodies = [][]byte{old, mark}
			w.bases = []uint64{0, 1}
		} else {
			w.bodies = [][]byte{append(bytes.Clone(old), mark...)}
			w.bases = []uint64{0}
		}
		frames, e := w.frames()
		if e != nil {
			t.Fatal(e)
		}
		var g transactionParts
		var ids []string
		var seqs []uint64
		receive := func(r journalRecord) error {
			var q journalDeleteObjectPayloadV2
			e := json.Unmarshal(r.payload, &q)
			if e != nil {
				return e
			}
			ids = append(ids, q.Archived.VersionID)
			seqs = append(seqs, r.seq)
			if q.Archived.ManifestUUID != q.Archived.VersionID {
				t.Fatal(q)
			}
			return nil
		}
		for i, f := range frames {
			e = g.feed(journalRecord{seq: uint64(101 + i), recType: f.recType, payload: f.payload}, receive)
			if e != nil {
				t.Fatal(e)
			}
			if split && i == 0 && len(ids) != 0 {
				t.Fatal("incomplete group visible")
			}
		}
		if len(ids) != 2 || ids[0] != a || ids[1] != b || seqs[0] != 101 {
			t.Fatal(ids, seqs)
		}
		if (seqs[1] > seqs[0]) != split {
			t.Fatal("history order", split, seqs)
		}
		t.Logf("versionTxn1751 split=%t sequences=%v explicit IDs retained=%t all rows delivered only after final part", split, seqs, ids[0] == a && ids[1] == b)
	}
}
