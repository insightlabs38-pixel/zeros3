package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type postingRow5085 struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	Project string `json:"project"`
	V       uint64 `json:"v"`
}
type postingPair5085 struct{ tuple, key string }

func pack5085(keys []string) []byte {
	b := binary.AppendUvarint(nil, uint64(len(keys)))
	prev := ""
	for _, k := range keys {
		p := 0
		for p < len(prev) && p < len(k) && prev[p] == k[p] {
			p++
		}
		b = binary.AppendUvarint(b, uint64(p))
		b = binary.AppendUvarint(b, uint64(len(k)-p))
		b = append(b, k[p:]...)
		prev = k
	}
	return b
}
func unpack5085(b []byte) ([]string, error) {
	n, z := binary.Uvarint(b)
	if z <= 0 || n > uint64(len(b)/2) {
		return nil, fmt.Errorf("count")
	}
	b = b[z:]
	var keys []string
	prev := ""
	for i := uint64(0); i < n; i++ {
		p, z := binary.Uvarint(b)
		if z <= 0 || p > uint64(len(prev)) {
			return nil, fmt.Errorf("prefix")
		}
		b = b[z:]
		m, z := binary.Uvarint(b)
		if z <= 0 || m > uint64(len(b)-z) {
			return nil, fmt.Errorf("suffix")
		}
		b = b[z:]
		k := prev[:p] + string(b[:m])
		b = b[m:]
		if i > 0 && k <= prev {
			return nil, fmt.Errorf("order")
		}
		keys = append(keys, k)
		prev = k
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return keys, nil
}
func postingMap5085(rows []postingPair5085, width int) map[string][]byte {
	out := map[string][]byte{}
	if width < 0 {
		for _, r := range rows {
			out[r.tuple+"\x01"+r.key] = []byte{1}
		}
		return out
	}
	groups := map[string][]string{}
	for _, r := range rows {
		p := r.tuple + "\x01" + r.key[:width]
		groups[p] = append(groups[p], r.key[width:])
	}
	for k, v := range groups {
		sort.Strings(v)
		out[k] = pack5085(v)
	}
	return out
}
func TestGroupedPostingReference5085(t *testing.T) {
	root := os.Getenv("ZS_ROOT5085")
	var src []postingRow5085
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for i, p := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(root, p))
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(gz)
		sc.Buffer(make([]byte, 64<<10), 2<<20)
		for sc.Scan() {
			b := sc.Bytes()
			if i == 0 {
				var obj struct {
					Value string `json:"value"`
				}
				must(json.Unmarshal(b, &obj))
				b = []byte(obj.Value)
			}
			var v postingRow5085
			must(json.Unmarshal(b, &v))
			if len(v.ID) != 64 || v.Key == "" || v.Project == "" {
				t.Fatal(v)
			}
			v.ID = fmt.Sprint(i) + v.ID
			src = append(src, v)
		}
		must(sc.Err())
		must(gz.Close())
		must(f.Close())
	}
	if len(src) != 37559 {
		t.Fatal(len(src))
	}
	for _, profile := range []string{"project", "project+kind", "size"} {
		t.Run(profile, func(t *testing.T) {
			rows := make([]postingPair5085, len(src))
			tuples := map[string]bool{}
			for i, v := range src {
				var tuple string
				switch profile {
				case "project":
					tuple = string(IndexText(v.Project))
				case "project+kind":
					tuple = string(IndexText(v.Key))
				case "size":
					tuple = string(IndexInt(false, v.V))
				}
				rows[i] = postingPair5085{tuple, v.ID}
				tuples[tuple] = true
			}
			keys := make([]string, 0, len(tuples))
			for k := range tuples {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, width := range []int{-1, 0, 3} {
				s, e := OpenStore(t.TempDir())
				must(e)
				head, e := s.RecordsCreate("grouped posting reference")
				must(e)
				prev := map[string][]byte{}
				current := append([]postingPair5085(nil), rows...)
				for phase := 0; phase < 3; phase++ {
					if phase != 0 {
						n := 20
						if phase == 2 {
							n = 2048
						}
						for i := 0; i < n; i++ {
							j := (i*773 + phase*17) % len(current)
							current[j].tuple = keys[(i*113+phase)%len(keys)]
						}
					}
					enc := postingMap5085(current, width)
					var ops []RecordOp
					for k, v := range enc {
						if !bytes.Equal(prev[k], v) {
							ops = append(ops, RecordOp{Op: "put", Key: k, Value: v})
						}
					}
					for k := range prev {
						if _, ok := enc[k]; !ok {
							ops = append(ops, RecordOp{Op: "delete", Key: k})
						}
					}
					sort.Slice(ops, func(i, j int) bool { return ops[i].Key < ops[j].Key })
					var nb, cb int64
					start := time.Now()
					for off := 0; off < len(ops); off += 2048 {
						b := RecordBatch{Expect: head.Gen, Ops: ops[off:min(off+2048, len(ops))]}
						r, e := s.RecordsCommit(head.ID, &b)
						must(e)
						head = r.Root
						nb += r.NodeBytes
						cb += r.ChunkBytes
					}
					elapsed := time.Since(start)
					rd, e := s.RecordsOpen(head.ID, head.Gen)
					must(e)
					want := map[string]bool{}
					for _, r := range current {
						if want[r.tuple+"\x01"+r.key] {
							t.Fatal("duplicate source key")
						}
						want[r.tuple+"\x01"+r.key] = true
					}
					qstart := time.Now()
					var actual []string
					wantSorted := make([]string, 0, len(want))
					for k := range want {
						wantSorted = append(wantSorted, k)
					}
					sort.Strings(wantSorted)
					q := RecordsScan{Values: true, Limit: recScanMax}
					for {
						next, e := rd.Scan(q, func(r Record) error {
							if width < 0 {
								actual = append(actual, r.Key)
								return nil
							}
							ks, e := unpack5085(r.Value)
							if e != nil {
								return e
							}
							for _, k := range ks {
								actual = append(actual, r.Key+k)
							}
							return nil
						})
						must(e)
						if next == "" {
							break
						}
						q.After = next
					}
					if len(actual) != len(wantSorted) {
						t.Fatal("count", len(actual), len(wantSorted))
					}
					for i, k := range actual {
						if k != wantSorted[i] {
							t.Fatalf("order mismatch %d", i)
						}
					}
					allMS := time.Since(qstart)
					// Exact equality selection: sample real tuples from the observed distinct set.
					qstart = time.Now()
					var queried int
					for i := 0; i < min(24, len(keys)); i++ {
						prefix := keys[i*len(keys)/min(24, len(keys))] + "\x01"
						a := sort.SearchStrings(wantSorted, prefix)
						end, ok := recPrefixEnd(prefix)
						if !ok {
							t.Fatal("prefix")
						}
						z := sort.SearchStrings(wantSorted, end)
						var got []string
						q := RecordsScan{Prefix: prefix, Values: true, Limit: recScanMax}
						for {
							next, e := rd.Scan(q, func(r Record) error {
								if width < 0 {
									got = append(got, r.Key)
									return nil
								}
								ks, e := unpack5085(r.Value)
								if e != nil {
									return e
								}
								for _, k := range ks {
									got = append(got, r.Key+k)
								}
								return nil
							})
							must(e)
							if next == "" {
								break
							}
							q.After = next
						}
						if len(got) != z-a {
							t.Fatal("equality count")
						}
						for j, k := range got {
							if k != wantSorted[a+j] || !strings.HasPrefix(k, prefix) {
								t.Fatal("equality order")
							}
						}
						queried += len(got)
					}
					qMS := time.Since(qstart)
					must(rd.Close())
					seen := map[[32]byte]bool{}
					var nodes, raw int64
					var walk func(volRef)
					walk = func(r volRef) {
						if r.n == 0 || seen[r.sum] {
							return
						}
						seen[r.sum] = true
						nodes++
						raw += int64(r.n)
						n, e := s.mapNode(recMap, r)
						must(e)
						for _, k := range n.kids {
							walk(k)
						}
					}
					walk(head.tree)
					t.Logf("profile=%s width=%d phase=%d source_rows=%d tuple_count=%d native_rows=%d key_bytes=%d value_bytes=%d native_nodes=%d native_node_raw=%d changes=%d new_node_bytes=%d new_chunk_bytes=%d write_ms=%.3f all_ms=%.3f equality_rows=%d equality_ms=%.3f exact=true", profile, width, phase, len(current), len(keys), head.Records, head.KeyBytes, head.ValueBytes, nodes, raw, len(ops), nb, cb, float64(elapsed.Microseconds())/1000, float64(allMS.Microseconds())/1000, queried, float64(qMS.Microseconds())/1000)
					prev = enc
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v)
				}
				must(s.Close())
			}
		})
	}
}
