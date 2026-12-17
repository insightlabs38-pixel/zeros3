package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"testing"
)

func TestMA4652SignedWrappedBundle(t *testing.T) {
	r := newDF22Remote(t)
	root, _ := df38Setup(t, r, "ma4652", 6, 2<<20)
	cfg, e := readRemoteConfig(root)
	if e != nil {
		t.Fatal(e)
	}
	remote := newRemoteStore(cfg)
	defer remote.close()
	members := make([]remoteBundleMember, 12)
	for i := range members {
		members[i] = remoteBundleMember{ID: fmt.Sprintf("%064x", i+1), Offset: int64(i * 75000), Size: 65000}
	}
	trailer, e := json.Marshal(remoteBundleTrailer{Members: members})
	if e != nil {
		t.Fatal(e)
	}
	for _, end := range []int{7, len(trailer) / 2} {
		body := make([]byte, (2<<20)+end-len(trailer)-16)
		if len(body) <= 1<<20 || end >= len(trailer)+16 {
			t.Fatal("no wrap fixture", end, len(body), len(trailer))
		}
		body = append(body, trailer...)
		body = binary.LittleEndian.AppendUint64(body, uint64(len(trailer)))
		body = append(body, remoteBundleMagic...)
		sum := sha256.Sum256(body)
		key := fmt.Sprintf("bundles/%x%s", sum, remoteBundleSuffix)
		if e = remote.upload(t.Context(), key, bytes.NewReader(body), int64(len(body))); e != nil {
			t.Fatal(e)
		}
		entry, ok := remoteEntryForKey(key)
		if !ok {
			t.Fatal(key)
		}
		entry.Size, entry.SHA256 = int64(len(body)), sum
		now := remote.snapshot()
		if e = verifyRemoteObject(t.Context(), remote, key, &imageObject{entry: entry, members: members}); e != nil {
			t.Fatal(e)
		}
		stats := remote.snapshot()
		if stats.Gets-now.Gets != 1 || stats.GetBytes-now.GetBytes != entry.Size {
			t.Fatal("wrapped proof bypassed full stream", stats, now)
		}
		wrong := append([]remoteBundleMember(nil), members...)
		wrong[3].Size--
		if e = verifyRemoteObject(t.Context(), remote, key, &imageObject{entry: entry, members: wrong}); e == nil {
			t.Fatal("wrong extent passed wrapped proof")
		}
		t.Logf("MA4652 exact_wrap_end=%d trailer=%d full=%d", end, len(trailer), len(body))
	}
}
