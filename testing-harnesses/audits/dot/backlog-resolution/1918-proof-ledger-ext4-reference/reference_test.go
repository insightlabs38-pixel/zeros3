package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestProofAppendExt41918(t *testing.T) {
	mk := func(g uint64) ReplicaProof {
		return ReplicaProof{Generation: g, Commitment: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(g)))), At: time.Unix(int64(g)*60, 1234).UTC(), Since: g - 1, Chunks: int64(g), Bytes: int64(g) * 8192}
	}
	makeBase := func(n int) *replicaRecord {
		r := &replicaRecord{Format: "zeros3-replica", Version: 1, Series: "test-series", Replica: "test-store"}
		for i := 0; i < n; i++ {
			v := mk(uint64(i + 1))
			v.OldestRead = time.Unix(60, 1234).UTC()
			r.Proofs = append(r.Proofs, v)
		}
		return r
	}
	for _, n := range []int{256, 2048, 8192} {
		r := makeBase(n)
		base, e := json.MarshalIndent(r, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		base = append(base, '\n')
		var events []ReplicaProof
		for i := 0; i < 64; i++ {
			g := uint64(n + i + 1)
			if i%3 == 1 {
				g = uint64((i*17)%n + 1)
			}
			events = append(events, mk(g))
		}
		var expected *replicaRecord
		dir := t.TempDir()
		for _, arm := range []string{"native-stock", "grouped-reference", "append-reference"} {
			q := *r
			q.Proofs = slices.Clone(r.Proofs)
			var written, allocated int64
			var log *os.File
			var logname string
			if arm == "append-reference" {
				logname = filepath.Join(dir, "proof.log")
				log, e = os.Create(logname)
				if e != nil {
					t.Fatal(e)
				}
				h := journalHeader1912(base)
				_, e = log.Write(h)
				if e != nil {
					t.Fatal(e)
				}
				if e = log.Sync(); e != nil {
					t.Fatal(e)
				}
				written += int64(len(h))
				if e = syncDir(dir); e != nil {
					t.Fatal(e)
				}
			}
			st := time.Now()
			for i, p := range events {
				raw := p
				q.add(&p)
				if arm == "append-reference" {
					b, e := journalFrame1912(uint64(i+1), raw)
					if e != nil {
						t.Fatal(e)
					}
					if _, e = log.Write(b); e != nil {
						t.Fatal(e)
					}
					if e = log.Sync(); e != nil {
						t.Fatal(e)
					}
					written += int64(len(b))
				} else {
					path := filepath.Join(dir, "record.json")
					if arm == "native-stock" {
						e = q.write(path)
					} else {
						e = groupedProofWrite(&q, path, 128)
					}
					if e != nil {
						t.Fatal(e)
					}
					st, e := os.Stat(path)
					if e != nil {
						t.Fatal(e)
					}
					written += st.Size()
					allocated += st.Sys().(*syscall.Stat_t).Blocks * 512
				}
			}
			wall := time.Since(st)
			if arm == "append-reference" {
				if e = log.Close(); e != nil {
					t.Fatal(e)
				}
				logStat, e := os.Stat(logname)
				if e != nil {
					t.Fatal(e)
				}
				allocated = logStat.Sys().(*syscall.Stat_t).Blocks * 512
				data, e := os.ReadFile(logname)
				if e != nil {
					t.Fatal(e)
				}
				got, count, e := replay1912(base, data)
				if e != nil || count != 64 || !reflect.DeepEqual(got, &q) {
					t.Fatal("full event replay", count, e)
				}
				if n == 256 {
					last, e := journalFrame1912(64, events[63])
					if e != nil {
						t.Fatal(e)
					}
					short := data[:len(data)-len(last)]
					prefix := *r
					prefix.Proofs = slices.Clone(r.Proofs)
					for _, p := range events[:63] {
						prefix.add(&p)
					}
					for cut := 0; cut < len(last); cut++ {
						got, count, e := replay1912(base, data[:len(short)+cut])
						if e != nil || count != 63 || !reflect.DeepEqual(got, &prefix) {
							t.Fatal("incomplete suffix", cut, count, e)
						}
					}
					changed := bytes.Clone(data)
					changed[len(changed)-1] ^= 1
					if _, _, e = replay1912(base, changed); e == nil {
						t.Fatal("complete altered frame accepted")
					}
					other := bytes.Clone(base)
					other[len(other)-1] = ' '
					if _, _, e = replay1912(other, data); e == nil {
						t.Fatal("unbound checkpoint accepted")
					}
					t.Logf("lastFrameCutCases=%d", len(last))
				}
			}
			if expected == nil {
				expected = &q
			} else if !reflect.DeepEqual(expected, &q) {
				t.Fatal("complete exact proof sequence")
			}
			t.Logf("initialRows=%d arm=%s operations=%d originalCheckpointBytes=%d incrementalWrittenBytes=%d allocatedSnapshotsBytes=%d localWall=%v finalRows=%d", n, arm, len(events), len(base), written, allocated, wall, len(q.Proofs))
		}
	}
}
