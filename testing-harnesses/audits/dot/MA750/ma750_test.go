package main

import (
	"strings"
	"testing"
)

func TestMA750GraphCanonicalRootIdentity(t *testing.T) {
	const canonical = "01234567-89ab-4def-8123-0123456789ab"
	for i := range len(canonical) {
		for b := range 256 {
			x := []byte(canonical)
			x[i] = byte(b)
			id := string(x)
			v, ok := nsParseUUID(id)
			if ok && string(nsAppendUUID(nil, v[:])) != id {
				t.Fatal("parse accepts a noncanonical value")
			}
		}
	}
	var d snapshotDescriptorV1
	for i, x := range []string{canonical, strings.ToUpper(canonical), "abc", canonical + "!", canonical[:35]} {
		d.Entries = append(d.Entries, snapshotEntryV1{Key: string(rune('a' + i)), ManifestUUID: x, ManifestSHA256: strings.Repeat("7", 64)})
	}
	g := newGraphSnap(&d, 0)
	if !g.kept || g.fp != graphSnapPrint(&d) || len(g.roots) != len(d.Entries) {
		t.Fatal("root capture")
	}
	for i, r := range g.roots {
		if r.id() != d.Entries[i].ManifestUUID || (i != 0) != (r.odd != "") {
			t.Fatal("root identity")
		}
	}
	if newGraphSnap(&d, graphSnapRootCap).kept {
		t.Fatal("cap exceeded")
	}
}
