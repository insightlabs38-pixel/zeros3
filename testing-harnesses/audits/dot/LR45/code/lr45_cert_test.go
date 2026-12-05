package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
)

func TestLR45CertificatesGeometry(t *testing.T) {
	mk := func(s string) chunkRef {
		return chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(s))), Length: int64(len(s))}
	}
	a, b, c := mk("aaaa"), mk("bbbb"), mk("cccc")
	refs := []chunkRef{a, b, a, c, a, b, a, c}
	// Every page begins with a. Page 1's following chunk is unequal to
	// page 0, so it needs its own representative, not an alias to page 0.
	want := []dwDcoreWAlias{{2, 4, 0}}
	if got := lr45CrossChunkAliases(refs, 32, 8); !slices.Equal(got, want) {
		t.Fatalf("aliases=%v want=%v", got, want)
	}
	if got := lr45ChunkAliases(refs, 32, 8); len(got) != 0 {
		t.Fatalf("single-chunk must not certify across boundaries: %v", got)
	}
	if got := lr45CrossChunkAliases(refs, 31, 8); len(got) != 0 {
		t.Fatal("mismatched total committed aliases")
	}
	refs = append(refs, mk("aa"))
	if got := lr45CrossChunkAliases(refs, 34, 8); !slices.Equal(got, want) {
		t.Fatalf("partial end produced unexpected alias %v", got)
	}
	refs[3].SHA256 = "not a validated digest"
	if got := lr45CrossChunkAliases(refs, 34, 8); len(got) != 0 {
		t.Fatal("invalid reference committed aliases")
	}
}
