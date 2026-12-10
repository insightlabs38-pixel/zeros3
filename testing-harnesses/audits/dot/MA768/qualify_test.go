package main

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"
)

func TestMA768SeparateVersionWire(t *testing.T) {
	id := "0190a000-0000-7000-8000-000000000768"
	ver := "0190a000-0000-7000-8000-000000000769"
	prevID := "0190a000-0000-7000-8000-000000000768"
	prevVer := "0190a000-0000-7000-8000-000000000770"
	body := sha256.Sum256([]byte("native compact put"))
	prevBody := sha256.Sum256([]byte("native previous root"))
	for _, tag := range []string{"b0693bf889dd4b33a35a49f7a7662379", "proof-tag-17"} {
		for _, separate := range []bool{false, true} {
			v, vp := id, prevID
			if separate {
				v, vp = ver, prevVer
			}
			want := journalPutPayloadV2{
				Bucket: "b", Key: "snapshot/latest", ManifestUUID: id, VersionID: v, Size: 427, ETag: tag, ContentType: "application/json",
				Previous: &journalArchivedVersionPayload{
					ManifestSHA256: hex.EncodeToString(prevBody[:]), ManifestUUID: prevID, VersionID: vp, Size: 42, ETag: tag, ContentType: "application/json",
					ArchivedAt: time.Unix(1810000000, 23450000).UTC(), Reason: historyReasonOverwritten,
				},
			}
			frame := encodeJournalBinPut(want, body)
			var got journalPutPayloadV2
			d, e := decodeJournalBinPut(frame, &got)
			mustOK(t, e)
			if d != body || !reflect.DeepEqual(got, want) {
				t.Fatalf("native compact decoding changed for separate=%t", separate)
			}
		}
	}
}
