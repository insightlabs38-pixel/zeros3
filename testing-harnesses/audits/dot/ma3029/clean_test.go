package main

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

func TestMA3029SignedSingleDigest(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	f := df93Server(t, s)
	mustPutObject(t, s, "b", "probe", make([]byte, 4<<20), "application/octet-stream", nil)
	probe, e := fetchSourceDescriptor(f("b", "probe"))
	mustOK(t, e)
	if len(probe.Chunks) < 2 || probe.Chunks[0] != probe.Chunks[1] {
		t.Fatal("fixed repeated chunk size not observed")
	}
	size := int(probe.Chunks[0].Length)
	a := make([]byte, 128*size)
	b := bytes.Clone(a)
	for i := range size / 2 {
		b[32*size+i] = 255
	}
	mustPutObject(t, s, "b", "same-a", a, "application/octet-stream", nil)
	mustPutObject(t, s, "b", "same-b", a, "application/octet-stream", map[string]string{"side": "B"})
	mustPutObject(t, s, "b", "foil", b, "application/octet-stream", nil)
	x, e := fetchSourceDescriptor(f("b", "same-a"))
	mustOK(t, e)
	y, e := fetchSourceDescriptor(f("b", "same-b"))
	mustOK(t, e)
	if len(x.Chunks) < 128 {
		t.Fatal("expected wide repeated signed descriptor", len(x.Chunks))
	}
	singleton := ma3017ReferenceDiff(x, y)
	if singleton.UniqueChunksA != 1 || singleton.UniqueChunksB != 1 || !singleton.ContentEqual {
		t.Fatal("reroute fixture does not have one digest", singleton.UniqueChunksA, singleton.UniqueChunksB, singleton.ContentEqual)
	}
	for i := range 18 {
		key := "same-b"
		if i%3 == 0 {
			key = "foil"
		}
		y, e := fetchSourceDescriptor(f("b", key))
		mustOK(t, e)
		got, e := diffObjects(f("b", "same-a"), f("b", key))
		mustOK(t, e)
		if !reflect.DeepEqual(got, ma3017ReferenceDiff(x, y)) {
			t.Fatal(key, i)
		}
	}
	t.Log("MA3029 signed single-digest comparisons exact=18")
}

func TestMA3029SampleFoil(t *testing.T) {
	a := syncObjectDescriptor{Size: 16384 * 4096}
	for i := range 16384 {
		id := 1
		if i == 4096 {
			id = 2
		}
		a.Chunks = append(a.Chunks, syncChunkDescriptor{SHA256: fmt.Sprintf("%064x", id), Length: 4096})
	}
	got := buildObjectDiff(a, a)
	if got.UniqueChunksA != 2 || !reflect.DeepEqual(got, ma3017ReferenceDiff(a, a)) {
		t.Fatal("matching samples hid different row")
	}
}
