package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMA3118EncodedHistoryParity(t *testing.T) {
	rng := rand.New(rand.NewPCG(3118, 5))
	exact, invalid := 0, 0
	for _, n := range []int{1, 2, 7, 17, 64} {
		for rep := 0; rep < 64; rep++ {
			list := make([]*historyVersionEntry, n)
			for i := range list {
				uid := fmt.Sprintf("00000000-0000-0000-0000-%012x", i+1)
				if (i+rep)%2 == 0 {
					uid = fmt.Sprintf("legacy/id/雪/%d", i)
				}
				version := uid
				switch (i/2 + rep) % 3 {
				case 1:
					version = fmt.Sprintf("00000000-0000-0000-0011-%012x", i+1)
				case 2:
					version = fmt.Sprintf("VERSION-%d-Ε", i)
				}
				when := time.Unix(int64(1+rng.IntN(5000000)), int64(rng.IntN(1000000000))).UTC()
				if (i/3+rep)%2 != 0 {
					when = when.In(time.FixedZone("", (rep%12)*1800))
				}
				etag := strings.Repeat("f", 32)
				if (i/5+rep)%2 == 0 {
					etag = fmt.Sprintf("opaque ETag/%d", i)
				}
				seq := uint64(1 + i)
				if rep%7 == 0 {
					seq = ^uint64(0) - uint64(i)
				}
				list[i] = &historyVersionEntry{manifestUUID: uid, versionID: version, etag: etag, seq: seq,
					archivedAt: when, size: int64(100 + i), reason: []string{"deleted", "overwritten", "other"}[rep%3],
					contentType: []string{"text/plain", "application/manifest", ""}[i%3], manifestSHA256: [32]byte{byte(i), byte(rep)}}
			}
			dict := newNSDict(nil)
			payload, e := dict.appendHistory(nil, list)
			mustOK(t, e)
			gen := nsGen{strs: dict.strs}
			gotFull, e := gen.decodeHistory(payload)
			mustOK(t, e)
			for _, idx := range []int{0, n / 2, n - 1} {
				expected := gotFull[idx]
				got, e := gen.findEncodedHistoryVersion(payload, expected.versionID)
				mustOK(t, e)
				if !reflect.DeepEqual(got, expected) {
					t.Fatalf("history projection differs width=%d rep=%d index=%d", n, rep, idx)
				}
				exact++
			}
			if _, e := gen.findEncodedHistoryVersion(payload, "not indexed"); !errors.Is(e, errNoSuchVersion) {
				t.Fatal("missing version changed", e)
			}
			exact++
			for _, p := range [][]byte{payload[:len(payload)-1], append(append([]byte(nil), payload...), 0)} {
				_, fullErr := gen.decodeHistory(p)
				_, pointErr := gen.findEncodedHistoryVersion(p, gotFull[0].versionID)
				if !errors.Is(fullErr, errNSCorrupt) || !errors.Is(pointErr, errNSCorrupt) {
					t.Fatal("trailing validation differs", fullErr, pointErr)
				}
				invalid++
			}
		}
	}
	t.Logf("MA3118 exact history fields=%d invalid suffixes=%d", exact, invalid)
}
