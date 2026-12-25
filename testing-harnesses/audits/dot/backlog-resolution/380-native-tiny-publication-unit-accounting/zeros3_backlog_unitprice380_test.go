package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func up380TextLen(s string) int {
	var b [10]byte
	return binary.PutUvarint(b[:], uint64(len(s))) + len(s)
}

// Offline cost accounting only. Use native authenticated collection of
// actual owner-created publication units, native checked manifest reads and
// exact canonical journal payload reconstruction. No new unit encoding,
// redo path, authentication changes or key export.
func TestBacklogTxnUnitPrice380(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{1024, 4096, 16384} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if !s.txnOn() {
				t.Fatal("actual native txn writer unavailable")
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			want := map[string][]byte{}
			for i := range 384 {
				key := fmt.Sprintf("object/%04d", i%256)
				off := (i * 7919) % (len(raw) - size)
				p := raw[off : off+size]
				release := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
				if e != nil {
					release()
					t.Fatal(e)
				}
				_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
				release()
				if e != nil {
					t.Fatal(e)
				}
				want[key] = bytes.Clone(p)
			}
			var memo segScanMemo
			units, e := txnUnitsOf(s.root, s.format, true, &memo)
			if e != nil || len(units) == 0 {
				t.Fatal("actual unit collection", e)
			}
			var original, modeled, payload, duplicated, manifestBytes int64
			var puts, prior, fallback, checked int
			for _, u := range units {
				orig := int64(txnFixedBytes + len(u.tail) + len(u.frames))
				original += orig
				modeled += orig
				if !journalGroupFrames(u.frames, u.first, int(u.n), nil) {
					t.Fatal("native frame validation")
				}
				if !journalGroupFrames(u.frames, u.first, int(u.n), func(rec journalRecord) {
					if rec.recType != recordTypePutObjectRootV2 || !journalIsBinPut(rec.payload) {
						fallback++
						return
					}
					puts++
					var p journalPutPayloadV2
					digest, e := decodeJournalBinPut(rec.payload, &p)
					if e != nil {
						t.Fatal(e)
					}
					m, e := s.readVerifiedManifest(p.ManifestUUID, digest)
					if e != nil {
						t.Fatal(e)
					}
					if m.TotalLength != p.Size || m.ETag != p.ETag || m.ContentType != p.ContentType || m.VersionID != p.VersionID || m.ManifestUUID != p.ManifestUUID {
						t.Fatal("manifest is not equivalent source for current root metadata")
					}
					canonical := p
					canonical.Size, canonical.ETag, canonical.ContentType, canonical.VersionID = m.TotalLength, m.ETag, m.ContentType, m.VersionID
					v2 := rec.payload[3] == journalBinPut2[3]
					b := encodeJournalBinPutGen(canonical, digest, v2)
					if !bytes.Equal(b, rec.payload) {
						t.Fatal("exact canonical journal payload")
					}
					checked++
					// Retain full native predecessor encoding if present and all
					// journal frame headers/receipt bytes. Charge a conservative
					// separate type/version/flags envelope, bucket/key and exact
					// 16-byte manifest UUID plus 32-byte digest.
					noPrev := canonical
					noPrev.Previous = nil
					base := encodeJournalBinPutGen(noPrev, digest, v2)
					if len(base) == 0 || len(base) > len(b) {
						t.Fatal("cost model base")
					}
					prevBytes := len(b) - len(base)
					if p.Previous != nil {
						prior++
					}
					if _, ok := nsParseUUID(p.ManifestUUID); !ok {
						fallback++
						return
					}
					ref := 6 + up380TextLen(p.Bucket) + up380TextLen(p.Key) + 16 + 32 + prevBytes
					payload += int64(len(b))
					manifestBytes += int64(m.TotalLength)
					saving := max(0, len(b)-ref)
					duplicated += int64(saving)
					modeled -= int64(saving)
				}) {
					t.Fatal("native frame walk")
				}
			}
			if checked == 0 || puts != checked {
				t.Fatal("no exact actual PUT payloads", puts, checked)
			}
			for k, v := range want {
				id, m, e := s.headServed("b", k)
				if e != nil || id.size != int64(len(v)) {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(len(v)))
				if e != nil || !bytes.Equal(got, v) {
					t.Fatal("current exact", e)
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("deep", e, vr.Issues)
			}
			t.Logf("bytes_each=%d total_puts=384 unsealed_units=%d exact_put_frames=%d with_predecessor=%d fallback=%d current_unit_bytes=%d modeled_unit_bytes=%d actual_journal_payload_bytes=%d duplicate_metadata_saving=%d logical_object_bytes=%d", size, len(units), checked, prior, fallback, original, modeled, payload, duplicated, manifestBytes)
		})
	}
}
