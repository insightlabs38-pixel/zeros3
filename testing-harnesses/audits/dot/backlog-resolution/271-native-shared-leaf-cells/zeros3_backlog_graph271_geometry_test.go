package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogGraph271LeafGeometry(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(raw))}, bytes.NewReader(raw))
	if e != nil {
		t.Fatal(e)
	}
	a := s.analyzeManifest(ent.manifestUUID, ent.manifestSHA256, nil)
	var leaves []graphLeafSpan
	b := s.analyzeManifestLeaves(ent.manifestUUID, ent.manifestSHA256, nil, &leaves)
	if !a.ok || !reflect.DeepEqual(a, b) || len(leaves) == 0 {
		t.Fatal("complete existing analysis equality")
	}
	data, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	m, _, e := decodePagedManifest(data, false, false, nil)
	if e != nil {
		t.Fatal(e)
	}
	var got []graphLeafSpan
	first := 0
	e = listWalk(&m.pages.list, 0, 0, m.pages.list.bytes, s.listNodeStored(nil), func(r *listRef, _, rows []byte, _ int64, e error) {
		if e == nil && r.level == 0 {
			n := len(rows) / manifestBinChunk
			got = append(got, graphLeafSpan{r.sum, first, n})
			first += n
		}
	})
	if e != nil || !reflect.DeepEqual(leaves, got) {
		t.Fatal("exact verified leaf provenance", e)
	}
}
