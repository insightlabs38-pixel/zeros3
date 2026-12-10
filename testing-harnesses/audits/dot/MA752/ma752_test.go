package main

import (
	"bytes"
	"crypto/sha256"
	"strings"
	"testing"
)

func TestMA752GraphDigestExact(t *testing.T) {
	for _, n := range []int{0, 1, 3, 16, 129} {
		d := snapshotDescriptorV1{SnapshotID: "snapshot", SourceBucket: "bucket\x00suffix"}
		for i := range n {
			d.Entries = append(d.Entries, snapshotEntryV1{Key: strings.Repeat("±", i*321) + "\x00k", ManifestUUID: strings.Repeat("a", 36), ManifestSHA256: strings.Repeat("7", 64)})
		}
		var ref bytes.Buffer
		appendField := func(s string) { ref.WriteString(s); ref.WriteByte(0) }
		appendField(d.SnapshotID)
		appendField(d.SourceBucket)
		for _, e := range d.Entries {
			appendField(e.Key)
			appendField(e.ManifestUUID)
			appendField(e.ManifestSHA256)
		}
		if graphSnapPrint(&d) != sha256.Sum256(ref.Bytes()) {
			t.Fatal("fingerprint is not byte-identical")
		}
	}
}
