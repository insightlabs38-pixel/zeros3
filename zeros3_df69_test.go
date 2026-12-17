package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

// DF69: replay decodes compact PUTs through decodeJournalBinPutTo (interned
// strings, one-allocation namespace key, raw archived digest) and JSON
// PUT/DELETE v2 payloads by value. These tests pin both against the
// public decoder and against the live namespace.

func df69CheckBinPut(t *testing.T, data []byte) {
	t.Helper()
	var ref journalPutPayloadV2
	refSum, refErr := decodeJournalBinPut(data, &ref)
	var p journalPutPayloadV2
	var prev journalArchivedVersionPayload
	var prevSum [32]byte
	var ck string
	in := &strIntern{m: map[string]string{}}
	sum, hasPrev, err := decodeJournalBinPutTo(data, &p, &prev, &prevSum, in, &ck)
	if fmt.Sprint(refErr) != fmt.Sprint(err) {
		t.Fatalf("error %v, reference %v", err, refErr)
	}
	if err != nil {
		return
	}
	if sum != refSum || hasPrev != (ref.Previous != nil) {
		t.Fatalf("digest or predecessor differs")
	}
	if ck != nsKey(ref.Bucket, ref.Key) {
		t.Fatalf("namespace key %q, want %q", ck, nsKey(ref.Bucket, ref.Key))
	}
	if hasPrev {
		if hex.EncodeToString(prevSum[:]) != ref.Previous.ManifestSHA256 {
			t.Fatal("archived digest differs")
		}
		prev.ManifestSHA256 = ref.Previous.ManifestSHA256
		if prev != *ref.Previous {
			t.Fatalf("archived payload %+v, want %+v", prev, *ref.Previous)
		}
	}
	ref.Previous = nil
	if p != ref {
		t.Fatalf("payload %+v, want %+v", p, ref)
	}
}

func df69RandomPut(r *rand.Rand) (journalPutPayloadV2, [32]byte) {
	pick := func(xs ...string) string { return xs[r.IntN(len(xs))] }
	uuid := func() string {
		var b [16]byte
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return string(nsAppendUUID(nil, b[:]))
	}
	md5 := func() string {
		var b [16]byte
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return hex.EncodeToString(b[:])
	}
	var sum [32]byte
	for i := range sum {
		sum[i] = byte(r.Uint32())
	}
	id := uuid()
	p := journalPutPayloadV2{Bucket: pick("b", "bucket-2", "é"), Key: pick("k", "dir/key", "ü/κ", fmt.Sprint(r.Uint32())),
		ManifestUUID: id, ManifestSHA256: hex.EncodeToString(sum[:]), Size: r.Int64N(1 << 40),
		ETag: pick(md5(), md5()+"-3", ""), ContentType: pick("", "text/plain", "application/octet-stream"), VersionID: pick(id, uuid())}
	if r.IntN(2) == 0 {
		var old [32]byte
		old[0] = byte(r.Uint32())
		pid := uuid()
		p.Previous = &journalArchivedVersionPayload{VersionID: pick(pid, uuid()), ManifestUUID: pid,
			ManifestSHA256: hex.EncodeToString(old[:]), Size: r.Int64N(1 << 20), ETag: pick(md5(), "x"),
			ContentType: pick("", "text/plain"), Reason: historyReasonOverwritten,
			ArchivedAt: time.Unix(r.Int64N(1<<33), r.Int64N(1e9)).UTC()}
	}
	return p, sum
}

func TestDF69BinPutDecodeEquivalence(t *testing.T) {
	r := rand.New(rand.NewPCG(69, 1))
	encoded := 0
	for range 4000 {
		p, sum := df69RandomPut(r)
		data := encodeJournalBinPut(p, sum)
		if data == nil {
			continue
		}
		encoded++
		df69CheckBinPut(t, data)
		// Damaged and truncated forms must fail (or succeed) identically.
		for range 8 {
			d := bytes.Clone(data)
			switch r.IntN(3) {
			case 0:
				d[r.IntN(len(d))] ^= byte(1 + r.IntN(255))
			case 1:
				d = d[:r.IntN(len(d))]
			default:
				d = append(d, byte(r.Uint32()))
			}
			df69CheckBinPut(t, d)
		}
	}
	if encoded < 1000 {
		t.Fatalf("only %d compact payloads", encoded)
	}
}

func FuzzDF69BinPutDecode(f *testing.F) {
	r := rand.New(rand.NewPCG(69, 2))
	for range 8 {
		p, sum := df69RandomPut(r)
		if data := encodeJournalBinPut(p, sum); data != nil {
			f.Add(data)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) { df69CheckBinPut(t, data) })
}

// The by-value JSON decoders must agree with the fast-then-encoding/json
// sequence they replace, including payloads the fast scanner refuses.
func TestDF69JSONDecodeEquivalence(t *testing.T) {
	r := rand.New(rand.NewPCG(69, 3))
	in := &strIntern{m: map[string]string{}}
	for i := range 3000 {
		p, _ := df69RandomPut(r)
		put, _ := json.Marshal(p)
		del, _ := json.Marshal(journalDeleteObjectPayloadV2{Bucket: p.Bucket, Key: p.Key, Archived: journalArchivedVersionPayload{
			VersionID: p.VersionID, ManifestUUID: p.ManifestUUID, ManifestSHA256: p.ManifestSHA256, Size: p.Size, ETag: p.ETag,
			ContentType: p.ContentType, ArchivedAt: time.Unix(int64(i)*7919, int64(i)).UTC(), Reason: historyReasonDeleted}})
		if i%3 == 1 { // extra member or reordered/escaped forms push some payloads to encoding/json
			put = append(put[:len(put)-1], []byte(`,"x":1}`)...)
			del = bytes.Replace(del, []byte(`"key":"`), []byte(`"key":"A`), 1)
		}
		if i%7 == 2 {
			put = put[:len(put)/2]
		}
		var refPut journalPutPayloadV2
		var refErr error
		if !decodePutV2Fast(put, &refPut, in) {
			refPut = journalPutPayloadV2{}
			refErr = json.Unmarshal(put, &refPut)
		}
		got, err := decodePutV2JSON(put, in)
		if fmt.Sprint(err) != fmt.Sprint(refErr) || (err == nil && df69PutString(got) != df69PutString(refPut)) {
			t.Fatalf("put %s: %+v %v, reference %+v %v", put, got, err, refPut, refErr)
		}
		var refDel journalDeleteObjectPayloadV2
		refErr = nil
		if !decodeDeleteV2Fast(del, &refDel, in) {
			refDel = journalDeleteObjectPayloadV2{}
			refErr = json.Unmarshal(del, &refDel)
		}
		gotDel, err := decodeDeleteV2JSON(del, in)
		if fmt.Sprint(err) != fmt.Sprint(refErr) || gotDel != refDel {
			t.Fatalf("delete %s: %+v %v, reference %+v %v", del, gotDel, err, refDel, refErr)
		}
	}
}

func df69PutString(p journalPutPayloadV2) string {
	prev := p.Previous
	p.Previous = nil
	if prev == nil {
		return fmt.Sprintf("%+v", p)
	}
	return fmt.Sprintf("%+v %+v", p, *prev)
}

func df69Dump(t *testing.T, s *Store, keys []string) string {
	t.Helper()
	var b bytes.Buffer
	for _, k := range keys {
		e, err := s.objFind("b", k)
		mustOK(t, err)
		if e != nil {
			fmt.Fprintf(&b, "%s %+v\n", k, *e)
		}
		h, err := s.histFind("b", k)
		mustOK(t, err)
		for _, v := range h {
			c := *v
			at := c.archivedAt.Format(time.RFC3339Nano)
			c.archivedAt = time.Time{}
			fmt.Fprintf(&b, "%s hist %+v %s\n", k, c, at)
		}
	}
	return b.String()
}

// Replay of both journal encodings reproduces the live namespace exactly,
// objects and retained history, across overwrites and deletes.
func TestDF69ReplayMatchesLiveNamespace(t *testing.T) {
	for _, compact := range []string{"auto", "off"} {
		t.Run(compact, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_COMPACT", compact)
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			var keys []string
			for i := range 40 {
				keys = append(keys, fmt.Sprintf("d%d/k%02d", i%3, i))
			}
			r := rand.New(rand.NewPCG(69, 4))
			types := []string{"text/plain", "application/json", ""}
			for i := range 600 {
				k := keys[r.IntN(len(keys))]
				if r.IntN(5) == 0 {
					_ = s.DeleteObject("b", k)
					continue
				}
				_, err := s.PutObject("b", k, []byte(fmt.Sprint("v", i)), types[i%3], nil)
				mustOK(t, err)
			}
			s.mu.Lock()
			live := df69Dump(t, s, keys)
			s.mu.Unlock()
			mustOK(t, s.Close())
			for _, ckpt := range []bool{false, true} {
				s, err = openStore(dir, false, ckpt)
				mustOK(t, err)
				s.mu.Lock()
				got := df69Dump(t, s, keys)
				s.mu.Unlock()
				mustOK(t, s.Close())
				if got != live {
					t.Fatalf("checkpoint=%v: replayed namespace differs from live\nlive:\n%s\nreplayed:\n%s", ckpt, live, got)
				}
			}
		})
	}
}
