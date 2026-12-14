package main

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

// df100RandString draws from alphabets that exercise every branch of json's string encoding.
func df100RandString(rng *rand.Rand) string {
	alphabets := []string{
		"abcdefghijklmnopqrstuvwxyz0123456789-/._",
		"abc<>&\"\\'/ \t\n\r\x00\x1f\x7f",
		"abc\u00e9\u2028\u2029\U0001F600\ufffd",
		"ab\xff\xfe\xc3",
	}
	a := alphabets[rng.Intn(len(alphabets))]
	if rng.Intn(3) > 0 {
		a = alphabets[0]
	}
	n := rng.Intn(24)
	b := make([]byte, 0, n)
	for i := 0; i < n; i++ {
		b = append(b, a[rng.Intn(len(a))])
	}
	return string(b)
}

func df100RandDescriptor(rng *rand.Rand) snapshotDescriptorV1 {
	d := snapshotDescriptorV1{
		SnapshotFormatVersion: []int{snapshotFormatVersion, 0, -1, 7, 1 << 40}[rng.Intn(5)],
		SnapshotID:            newUUIDv7(),
		CreatedAt:             time.Unix(rng.Int63n(1<<34)-1<<33, rng.Int63n(1e9)).In([]*time.Location{time.UTC, time.FixedZone("x", 3600*rng.Intn(10)), time.Local}[rng.Intn(3)]),
		SourceBucket:          df100RandString(rng),
		SourcePrefix:          df100RandString(rng),
	}
	if rng.Intn(4) == 0 {
		d.SnapshotID = df100RandString(rng)
	}
	switch rng.Intn(6) {
	case 0: // nil entries
	case 1:
		d.Entries = []snapshotEntryV1{}
	default:
		for i := rng.Intn(20); i > 0; i-- {
			d.Entries = append(d.Entries, snapshotEntryV1{Key: df100RandString(rng), ManifestUUID: newUUIDv7(),
				ManifestSHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", Size: rng.Int63() - 1<<62,
				ETag: df100RandString(rng), ContentType: df100RandString(rng)})
		}
	}
	return d
}

// TestDF100SnapshotCodecMatchesJSON: the descriptor codec writes json.Marshal's exact bytes, and reads
// exactly what json.Unmarshal reads, for random descriptors and for single-byte damage to them.
func TestDF100SnapshotCodecMatchesJSON(t *testing.T) {
	rng := rand.New(rand.NewSource(100))
	fast := 0
	for i := 0; i < 4000; i++ {
		d := df100RandDescriptor(rng)
		want, werr := json.Marshal(d)
		got, gerr := appendSnapshotJSON(nil, d)
		if (werr == nil) != (gerr == nil) || !bytes.Equal(got, want) {
			t.Fatalf("encode %d: got %q (%v), want %q (%v)", i, got, gerr, want, werr)
		}
		if werr != nil {
			continue
		}
		inputs := [][]byte{want}
		for k := 0; k < 4 && len(want) > 0; k++ {
			m := bytes.Clone(want)
			const alphabet = "\"\\{}[],:0-9ax \n\xff"
			m[rng.Intn(len(m))] = alphabet[rng.Intn(len(alphabet))]
			inputs = append(inputs, m, m[:rng.Intn(len(m))])
		}
		for _, in := range inputs {
			if p, ok := parseSnapshotJSON(in); ok {
				fast++
				var j snapshotDescriptorV1
				if err := json.Unmarshal(in, &j); err != nil || !reflect.DeepEqual(p, j) {
					t.Fatalf("decode %q: fast %+v, json %+v (%v)", in, p, j, err)
				}
			}
		}
	}
	if fast < 1000 {
		t.Fatalf("fast path taken only %d times", fast)
	}
}

// FuzzDF100SnapshotCodec: whatever the canonical parser accepts, json.Unmarshal decodes identically
// (a time may still re-encode differently, as it does through json).
func FuzzDF100SnapshotCodec(f *testing.F) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 16; i++ {
		if b, err := json.Marshal(df100RandDescriptor(rng)); err == nil {
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		p, ok := parseSnapshotJSON(in)
		if !ok {
			return
		}
		var j snapshotDescriptorV1
		if err := json.Unmarshal(in, &j); err != nil || !reflect.DeepEqual(p, j) {
			t.Fatalf("decode %q: fast %+v, json %+v (%v)", in, p, j, err)
		}
	})
}
