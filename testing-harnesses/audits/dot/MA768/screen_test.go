package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma768CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}

func TestMA768NativeReopen(t *testing.T) {
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	for _, sh := range []struct {
		name, journal, compact string
		keys                   int
	}{{"insert", "j1", "auto", 4800}, {"overwrite", "j1", "auto", 480}, {"grouped", "j2", "auto", 480}, {"json", "j1", "off", 480}} {
		t.Run(sh.name, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", sh.journal)
			t.Setenv("ZEROS3_JOURNAL_COMPACT", sh.compact)
			root := t.TempDir()
			s, e := openStoreWithFeatures(root, true, false, false, false, false, storeResearch{binary: sh.journal == "j2"})
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			keyOf := func(i int) string { return fmt.Sprintf("logs/x%03d/app%03d/build-%06d", i%sh.keys/40, i%40, i%sh.keys) }
			for i := range 4800 {
				k := keyOf(i)
				_, e := s.PutObject("b", k, p1cBody(i, 153), "application/x-test", nil)
				mustOK(t, e)
			}
			history := func(in *Store) [][]historyVersionEntry {
				out := make([][]historyVersionEntry, sh.keys)
				n := 0
				for i := range out {
					rows, _, e := in.ListVersions("b", keyOf(i))
					mustOK(t, e)
					for _, r := range rows {
						out[i] = append(out[i], *r)
						n++
					}
				}
				if n != 4800-sh.keys {
					t.Fatalf("unexpected retained histories %d", n)
				}
				return out
			}
			current, hist := df40Namespace(t, s), history(s)
			mustOK(t, s.Close())
			f, e := os.Open(filepath.Join(root, "journal", "visibility.log"))
			mustOK(t, e)
			fi, e := f.Stat()
			mustOK(t, e)
			compact, json, separate := 0, 0, 0
			var payloadBytes, typeBytes, previousBytes int
			read := func(r journalRecord) error {
				if r.recType != recordTypePutObjectRootV2 {
					return nil
				}
				if !bytes.HasPrefix(r.payload, []byte(journalBinPut)) {
					json++
					return nil
				}
				compact++
				ma768UUID, ma768ETag = false, false
				var p journalPutPayloadV2
				want, e := decodeJournalBinPut(r.payload, &p)
				if e != nil {
					return e
				}
				payloadBytes += len(r.payload)
				typeBytes += len(appendManifestString(nil, p.ContentType))
				if p.Previous != nil {
					typeBytes += len(appendManifestString(nil, p.Previous.ContentType))
					prev := p
					prev.Previous = nil
					previousBytes += len(r.payload) - len(encodeJournalBinPut(prev, want))
				}
				if p.ManifestUUID != p.VersionID {
					separate++
				}
				ma768UUID, ma768ETag = true, true
				var q journalPutPayloadV2
				got, e := decodeJournalBinPut(r.payload, &q)
				ma768UUID, ma768ETag = false, false
				if got != want || e != nil || !df40PutValuesEqualMA768(p, q) {
					return fmt.Errorf("compact result differs")
				}
				return nil
			}
			var d journalScan
			var ce error
			if sh.journal == "j2" {
				d, _, ce, e = scanJournalGroups(f, 0, fi.Size(), 0, false, read)
			} else {
				d, ce, e = scanJournalRange(f, 0, fi.Size(), 0, false, read)
			}
			mustOK(t, e)
			mustOK(t, ce)
			mustOK(t, f.Close())
			if d.Damage != nil || compact+json != 4800 || sh.compact == "off" && json != 4800 || sh.compact != "off" && compact != 4800 {
				t.Fatalf("journal fixture %d / %d: %+v", compact, json, d.Damage)
			}
			t.Logf("FIXTURE %s compact=%d json=%d separate=%d bytes=%d payload=%d content_type_wire=%d archived_projection=%d", sh.name, compact, json, separate, fi.Size(), payloadBytes, typeBytes, previousBytes)
			for i := range 4 {
				ma768UUID, ma768ETag = i&1 != 0, i&2 != 0
				v, e := OpenStore(root)
				mustOK(t, e)
				if !maps.Equal(df40Namespace(t, v), current) || !reflect.DeepEqual(history(v), hist) {
					t.Fatal("native live and archived state differ")
				}
				mustOK(t, v.Close())
			}
			for r := range 9 {
				for slot := range 4 {
					i := (slot + r) % 4
					ma768UUID, ma768ETag = i&1 != 0, i&2 != 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					w, c := time.Now(), ma768CPU()
					for range 3 {
						v, e := OpenStore(root)
						mustOK(t, e)
						mustOK(t, v.Close())
					}
					wall, cpu := time.Since(w), ma768CPU()-c
					runtime.ReadMemStats(&b)
					t.Logf("MA768 shape=%s r=%d mode=%d cpu=%d wall=%d B=%d N=%d", sh.name, r, i, cpu, wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			ma768UUID, ma768ETag = false, false
		})
	}
}

func df40PutValuesEqualMA768(a, b journalPutPayloadV2) bool {
	x, y := a.Previous, b.Previous
	a.Previous, b.Previous = nil, nil
	return a == b && (x == nil && y == nil || x != nil && y != nil && *x == *y)
}
