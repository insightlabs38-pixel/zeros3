package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
	"unicode/utf8"
	"uuid"
)

func ma1307LegacyParse(payload []byte) (journalPruneHistoryPayload, error) {
	var p journalPruneHistoryPayload
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return p, fmt.Errorf("prune-history: %w", err)
	}
	if dec.More() || len(p.Entries) == 0 {
		return p, errors.New("prune-history: trailing data or no entries")
	}
	for _, e := range p.Entries {
		if e.Bucket == "" || e.Key == "" || !utf8.ValidString(e.Bucket) || !utf8.ValidString(e.Key) || len(e.VersionIDs) == 0 {
			return p, errors.New("prune-history: malformed entry")
		}
		for _, id := range e.VersionIDs {
			if u, err := uuid.Parse(id); err != nil || u.String() != id {
				return p, fmt.Errorf("prune-history: malformed version ID %q", id)
			}
		}
	}
	return p, nil
}

func TestMA1307PruneVersionCanonical(t *testing.T) {
	for _, id := range []string{
		"00000000-0000-0000-0000-000000000000", "f9e72af3-cad0-4000-8000-0400456789ab", "ffffffff-ffff-ffff-ffff-ffffffffffff",
		"F9E72AF3-CAD0-4000-8000-0400456789AB", "f9e72af3cad0400080000400456789ab",
		"urn:uuid:f9e72af3-cad0-4000-8000-0400456789ab", "{f9e72af3-cad0-4000-8000-0400456789ab}",
		" f9e72af3-cad0-4000-8000-0400456789ab ", "", "f9e72af3-cad0-4000-8000-0400456789a",
	} {
		wire, e := json.Marshal(journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{{Bucket: "retention", Key: "paper/λ/control", VersionIDs: []string{id}}}})
		mustOK(t, e)
		a, e := ma1307LegacyParse(wire)
		b, f := parsePruneHistoryPayload(wire)
		if (e == nil) != (f == nil) || (e != nil && e.Error() != f.Error()) || !reflect.DeepEqual(a, b) {
			t.Fatal("form differs", id, e, f)
		}
	}
	for _, n := range []int{20, 512, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			vs := make([]historyPruneVersion, 0, n)
			for i := range n {
				id := fmt.Sprintf("%08x-cad0-4000-8000-%012x", i+1, i+45)
				vs = append(vs, historyPruneVersion{Bucket: "retention", Key: fmt.Sprintf("cohort-%03d/object-%05d", i/84, i/7), VersionID: id})
			}
			frames, e := buildPruneFrames(vs, 48<<10)
			mustOK(t, e)
			expected := make([]journalPruneHistoryPayload, len(frames))
			for i, f := range frames {
				expected[i], e = ma1307LegacyParse(f)
				mustOK(t, e)
			}
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var got []journalPruneHistoryPayload
					for j := range 8 {
						got = make([]journalPruneHistoryPayload, len(frames))
						for i, f := range frames {
							if mode == 0 {
								got[i], e = ma1307LegacyParse(f)
							} else {
								got[i], e = parsePruneHistoryPayload(f)
							}
							if e != nil {
								t.Fatal(j, i, e)
							}
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(got, expected) {
						t.Fatal("positive parse differs", n, pair, mode)
					}
					t.Logf("ids=%d frames=%d pair=%d mode=%d wall=%d alloc=%d mallocs=%d", n, len(frames), pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
