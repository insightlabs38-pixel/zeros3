package main

// Exact owner test helper declarations extracted from zeros3_df145_test.go.
import (
	"encoding/binary"
	"bytes"
	"crypto/sha256"
	"testing"
)

func df145Walk(t testing.TB, get func([32]byte) []byte, sum [32]byte, level byte, rows, nodes *[][]byte) (n, total int64) {
	b := get(sum)
	*nodes = append(*nodes, sum[:])
	if string(b[:4]) != "ZCN1" || b[4] != level || !bytes.Equal(b[5:8], []byte{0, 0, 0}) {
		t.Fatalf("node %x: header %x", sum[:4], b[:8])
	}
	if b = b[8:]; level == 0 {
		for ; len(b) > 0; b = b[36:] {
			*rows = append(*rows, b[:36])
			n, total = n+1, total+int64(binary.LittleEndian.Uint32(b[32:]))
		}
		return n, total
	}
	for ; len(b) > 0; b = b[48:] {
		cn, ct := df145Walk(t, get, [32]byte(b), level-1, rows, nodes)
		if cn != int64(binary.LittleEndian.Uint32(b[36:])) || ct != int64(binary.LittleEndian.Uint64(b[40:])) ||
			len(get([32]byte(b))) != int(binary.LittleEndian.Uint32(b[32:])) {
			t.Fatalf("node %x: a child's counts are wrong", sum[:4])
		}
		n, total = n+cn, total+ct
	}
	return n, total
}

func df145Raw(t testing.TB, s *Store, id string, sha [32]byte) []byte {
	t.Helper()
	b, err := s.loadManifestBytes(id, sha)
	if err != nil || sha256.Sum256(b) != sha {
		t.Fatalf("manifest %s: %v", id, err)
	}
	return b
}

func df145Nodes(t testing.TB, s *Store, id string, sha [32]byte) (nodes []graphRef, rows [][]byte) {
	t.Helper()
	raw := df145Raw(t, s, id, sha)
	if string(raw[:4]) != "ZMF5" {
		return nil, nil
	}
	get := func(sum [32]byte) []byte {
		b, err := s.casRead(sum)
		if err != nil {
			t.Fatalf("node %x: %v", sum[:4], err)
		}
		return b
	}
	var sums [][]byte
	df145Walk(t, get, [32]byte(raw[6:]), raw[5], &rows, &sums)
	for _, b := range sums {
		nodes = append(nodes, graphRef{sum: [32]byte(b), n: int64(len(get([32]byte(b))))})
	}
	return nodes, rows
}

func df145Root(t testing.TB, s *Store, bucket, key string) *objectEntry {
	t.Helper()
	e, err := s.lookupObject(bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func df145Paged(t testing.TB, s *Store, bucket, key string) bool {
	e := df145Root(t, s, bucket, key)
	return isPagedManifest(df145Raw(t, s, e.manifestUUID, e.manifestSHA256))
}
