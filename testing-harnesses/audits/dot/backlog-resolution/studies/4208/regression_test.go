package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeFASTQRecordBatch4208(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	l := FASTQFileLimits{SourceBytes: 64 << 20, ManifestBytes: 4 << 20, TotalWireBytes: 64 << 20, RecordBytes: 4 << 20, TargetBlockBytes: 256 << 10, Blocks: 4096, Records: 1 << 20, Block: FASTQBlockLimits{RawBytes: 4 << 20, WireBytes: 8 << 20, WorkBytes: 16 << 20, Records: 4096, Runs: 1 << 18, LineBytes: 2 << 20}}
	var ids []struct {
		Name, WireSHA, RawSHA string
		RawBytes              int64
		Records               int
	}
	var rows []struct {
		File            string
		Records, Blocks int
		Queries         []struct {
			Mode                                                                           string
			Ordinals                                                                       []int
			OutputBytes                                                                    int64
			OutputSHA                                                                      string
			SingleDecodeBytes, GroupDecodeBytes                                            int64
			SingleDecodeCalls, GroupDecodeCalls, SingleGrammarRecords, GroupGrammarRecords int
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4196/out/result.json")
	must(e)
	must(json.Unmarshal(b, &ids))
	b, e = os.ReadFile("/tmp/zs-resume/studies/4207/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	if len(rows) != 10 || len(ids) != 10 {
		t.Fatal("source inventory")
	}
	var total, blocks int
	var single, group int64
	for i, f := range rows {
		t.Run(f.File, func(t *testing.T) {
			q := ids[i]
			if q.Name != f.File || q.Records != f.Records {
				t.Fatal("inventory")
			}
			dir := os.Getenv("ZS4143_INPUT")
			if strings.HasPrefix(f.File, "chicken-") || strings.HasPrefix(f.File, "insect-") {
				dir = os.Getenv("ZS4144_INPUT")
			}
			wire, e := os.ReadFile(filepath.Join(dir, f.File))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != q.WireSHA {
				t.Fatal("wire")
			}
			raw := wire
			if strings.HasSuffix(f.File, ".gz") {
				r, e := gzip.NewReader(bytes.NewReader(wire))
				must(e)
				raw, e = io.ReadAll(r)
				must(e)
				must(r.Close())
			}
			h := sha256.Sum256(raw)
			if fmt.Sprintf("%x", h) != q.RawSHA || int64(len(raw)) != q.RawBytes {
				t.Fatal("raw")
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			r, e := s.FileTreeImportExactFASTQ(ctx, bytes.NewReader(raw), int64(len(raw)), h, l)
			must(e)
			v, e := s.FileTreeOpenFASTQRecordFile(ctx, r.Root.Tree, r.Root.Gen, r.ManifestPath, r.Root.Commitment(), r.ManifestSHA, h, r.SourceSize, l)
			must(e)
			if f.Records != v.Records() || f.Blocks != r.Blocks {
				t.Fatal("exact actual geometry")
			}
			for _, p := range f.Queries {
				lim := FASTQRecordBatchLimits{len(p.Ordinals), p.GroupDecodeBytes, p.OutputBytes}
				start := time.Now()
				got, st, e := v.ReadRecords(ctx, p.Ordinals, lim)
				must(e)
				ns := time.Since(start).Nanoseconds()
				if len(got) != len(p.Ordinals) || st.Blocks != p.GroupDecodeCalls || st.DecodedBytes != p.GroupDecodeBytes || st.OutputBytes != p.OutputBytes || st.GrammarRecords != p.GroupGrammarRecords {
					t.Fatalf("actual exact stats %+v expected %+v", st, p)
				}
				digest := sha256.New()
				for j, x := range got {
					if x.SourceOffset < 0 || x.SourceOffset+int64(len(x.Bytes)) > int64(len(raw)) || !bytes.Equal(x.Bytes, raw[x.SourceOffset:x.SourceOffset+int64(len(x.Bytes))]) {
						t.Fatal("exact raw extent", j)
					}
					digest.Write(x.Bytes)
					if j == 0 || j == len(got)-1 || j%43 == 0 {
						one, e := v.ReadRecord(ctx, p.Ordinals[j])
						must(e)
						if one.SourceOffset != x.SourceOffset || !bytes.Equal(one.Bytes, x.Bytes) {
							t.Fatal("single identity")
						}
					}
				}
				if fmt.Sprintf("%x", digest.Sum(nil)) != p.OutputSHA {
					t.Fatal("independent exact order")
				}
				total += len(got)
				blocks += st.Blocks
				single += p.SingleDecodeBytes
				group += st.DecodedBytes
				t.Logf("actual %s requested=%d raw=%d->%d blocks=%d->%d grammar=%d->%d output=%d batchNS=%d", p.Mode, len(got), p.SingleDecodeBytes, st.DecodedBytes, p.SingleDecodeCalls, st.Blocks, p.SingleGrammarRecords, st.GrammarRecords, st.OutputBytes, ns)
				// Exact bound accepts; each individually insufficient bound returns no partial output.
				for _, bad := range []FASTQRecordBatchLimits{{lim.Records - 1, lim.DecodedBytes, lim.OutputBytes}, {lim.Records, lim.DecodedBytes - 1, lim.OutputBytes}, {lim.Records, lim.DecodedBytes, lim.OutputBytes - 1}} {
					x, z, e := v.ReadRecords(ctx, p.Ordinals, bad)
					if e == nil || x != nil || z != (FASTQRecordBatchStats{}) {
						t.Fatal("bound")
					}
				}
			}
			one, e := v.ReadRecord(ctx, 0)
			must(e)
			dup, _, e := v.ReadRecords(ctx, []int{0, 0}, FASTQRecordBatchLimits{2, int64(len(raw)), 2 * int64(len(one.Bytes))})
			must(e)
			dup[0].Bytes[0] ^= 1
			if !bytes.Equal(dup[1].Bytes, one.Bytes) {
				t.Fatal("duplicate alias")
			}
			good := FASTQRecordBatchLimits{4, int64(len(raw)), int64(len(raw)) * 4}
			for _, ord := range [][]int{{0, -1}, {0, v.Records()}} {
				x, z, e := v.ReadRecords(ctx, ord, good)
				if e == nil || x != nil || z != (FASTQRecordBatchStats{}) {
					t.Fatal("ordinal partial")
				}
			}
			x, z, e := v.ReadRecords(ctx, nil, good)
			must(e)
			if len(x) != 0 || z != (FASTQRecordBatchStats{}) {
				t.Fatal("empty")
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			x, z, e = v.ReadRecords(c, []int{0}, good)
			if e == nil || x != nil || z != (FASTQRecordBatchStats{}) {
				t.Fatal("cancel")
			}
			must(v.Close())
			x, z, e = v.ReadRecords(ctx, []int{0}, good)
			if e == nil || x != nil || z != (FASTQRecordBatchStats{}) {
				t.Fatal("close")
			}
		})
	}
	if total != 4133 || blocks != 543 || single != 856011085 || group != 137344946 {
		t.Fatalf("actual totals %d %d %d %d", total, blocks, single, group)
	}
}
