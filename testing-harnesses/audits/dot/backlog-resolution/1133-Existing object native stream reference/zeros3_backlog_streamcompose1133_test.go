package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func stream1133Phys(dir string) (int64, int64, error) {
	var logical, allocated int64
	err := filepath.Walk(dir, func(_ string, x os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if x.Mode().IsRegular() {
			logical += x.Size()
			if s, ok := x.Sys().(*syscall.Stat_t); ok {
				allocated += s.Blocks * 512
			}
		}
		return nil
	})
	return logical, allocated, err
}
func stream1133Verify(t *testing.T, c *streamClient, body []byte, rule streamRule) {
	t.Helper()
	ctx := context.Background()
	v, e := c.verify(ctx, false)
	if e != nil || len(v.Problems) != 0 || v.Bytes != int64(len(body)) {
		t.Fatalf("native stream verify %+v %v", v, e)
	}
	var full bytes.Buffer
	if e = c.read(ctx, &full, StreamQuery{}); e != nil || !bytes.Equal(full.Bytes(), body) {
		t.Fatal("full native stream", e)
	}
	p, e := newStreamParser(rule)
	if e != nil {
		t.Fatal(e)
	}
	var series string
	has := false
	for _, line := range bytes.Split(body, []byte("\n")) {
		if m, ok := p.line(line); ok {
			series = string(m.series)
			has = true
			break
		}
	}
	if !has {
		t.Fatal("fixture series")
	}
	for _, q := range []StreamQuery{{Series: []string{series}}, {Series: []string{"__absent1133__"}}} {
		var direct, selected bytes.Buffer
		tmp := &streamClient{ranges: true}
		if e = tmp.filter(&direct, p, body, streamMark{}, &q); e != nil {
			t.Fatal(e)
		}
		if e = c.read(ctx, &selected, q); e != nil || !bytes.Equal(selected.Bytes(), direct.Bytes()) {
			t.Fatal("native selection", e)
		}
	}
}
func TestBacklogStreamCompose1133(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1133_ROOT")
	ctx := context.Background()
	cases := []struct {
		name, path, sum string
		rule            streamRule
	}{
		{"HDFS", "data/HDFS_2k.log", "7c967000980c086ed55fa6544ba4f05fe66d44622795e890c68caf8bbb635035", streamRule{Match: `^(?P<time>\d{6} \d{6}).*?\b(?P<series>blk_[-]?\d+)`, TimeFormat: "060102 150405"}},
		{"Spark", "hold-data/Spark_2k.log", "2e8b9a37fc5c238253e0b8e18a8bd5e489671def91767ae1192d28c8e1f95901", streamRule{Match: `^(?P<time>\d{2}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \S+ (?P<series>[^:]+):`, TimeFormat: "06/01/02 15:04:05"}},
		{"BGL-prefix", "hold-data/BGL_2k.log", "2a819ea540909db682005c9cf948387a40729b5c2e9f19d430e29ce704825496", streamRule{Match: `^\S+ (?P<time>\d+) \S+ (?P<series>\S+)`, TimeFormat: "unix"}},
		{"Zookeeper-prefix", "hold-data/Zookeeper_2k.log", "e40e0af5ef9eb6e4097200f260b9d1f626b3676f861a432e87977242e75543d8", streamRule{Match: `^(?P<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d+) - \S+ +\[(?P<series>[^@]+)@\d+\]`, TimeFormat: "2006-01-02 15:04:05,000"}},
	}
	for _, z := range cases {
		t.Run(z.name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "f49-measure", z.path))
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != z.sum {
				t.Fatal("source pin")
			}
			// A stream indexes complete lines. Explicitly take exact complete-line prefix.
			n := bytes.LastIndexByte(raw, '\n') + 1
			body := raw[:n]
			if n < 1<<10 {
				t.Fatal("source too short")
			}
			size := int64(len(body))
			sha := fmt.Sprintf("%x", sha256.Sum256(body))
			for _, compose := range []bool{false, true} {
				t.Run(fmt.Sprintf("compose=%t", compose), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					peer := df145Serve(t, s)
					// Both arms begin with the same genuine existing source object.
					source, e := s.PutObject("b", "existing", body, "", nil)
					if e != nil {
						t.Fatal(e)
					}
					before, allocBefore, e := stream1133Phys(dir)
					if e != nil {
						t.Fatal(e)
					}
					c, e := newStreamClient(peer, "s3://b/stream")
					if e != nil {
						t.Fatal(e)
					}
					cfg := StreamAppendConfig{Rule: z.rule, Segment: size, Block: 4 << 10, Batch: 64 << 10, At: 0}
					var reused int64
					at := time.Now()
					if !compose {
						end, e := c.append(ctx, bytes.NewReader(body), cfg)
						if e != nil || end != size {
							t.Fatal("ordinary native append", end, e)
						}
					} else {
						if end, e := c.append(ctx, bytes.NewReader(nil), cfg); e != nil || end != 0 {
							t.Fatal("native empty stream header", end, e)
						}
						cat, e := c.catalog(ctx)
						if e != nil {
							t.Fatal(e)
						}
						// Test-only composition using existing local native API, no external or
						// new production route. Existing segment key must not exist.
						res, e := s.Compose(ctx, ComposeRequest{Version: 2, Bucket: "b", Key: c.key("log", 0), Sources: []ComposeSource{{Bucket: "b", Key: "existing", ETag: source.etag}}, Size: &size, SHA256: sha, CutAtRanges: true, cond: putCondition{ifNoneMatchStar: true}})
						if e != nil || res.Size != size || res.SHA256 != sha {
							t.Fatal("exact local composition", res, e)
						}
						reused = res.Reused
						// Re-read the actually published composed object and build the ordinary
						// stream index with exact chain and native close/publication ordering.
						entry, manifest, e := s.HeadObject("b", c.key("log", 0))
						if e != nil {
							t.Fatal(e)
						}
						rr := s.openObjectReader(manifest, byteRange{0, entry.size - 1})
						var actual bytes.Buffer
						for {
							p, e := rr.next()
							actual.Write(p)
							if e == io.EOF {
								break
							}
							if e != nil {
								rr.close()
								t.Fatal(e)
							}
						}
						rr.close()
						if !bytes.Equal(actual.Bytes(), body) {
							t.Fatal("composed source identity")
						}
						ix := cat.indexer(cat.parser, 0, cat.before(0))
						ix.add(actual.Bytes())
						o := &streamOpenLog{base: 0, size: size, etag: res.ETag, x: ix}
						if _, e = c.closeLog(ctx, cat, o); e != nil {
							t.Fatal("native close", e)
						}
					}
					elapsed := time.Since(at)
					stream1133Verify(t, c, body, z.rule)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
						t.Fatal(e)
					}
					if _, e = repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01}); e != nil {
						t.Fatal(e)
					}
					after, allocAfter, e := stream1133Phys(dir)
					if e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("deep stored source and stream", v, e)
					}
					peer2 := df145Serve(t, s)
					c2, e := newStreamClient(peer2, "s3://b/stream")
					if e != nil {
						t.Fatal(e)
					}
					stream1133Verify(t, c2, body, z.rule)
					t.Logf("streamcompose1133 family=%s compose=%t original_file_bytes=%d complete_source_bytes=%d before_store=%d settled_store=%d before_fs_alloc=%d settled_fs_alloc=%d reused_bytes=%d operation_wall_ns=%d", z.name, compose, len(raw), len(body), before, after, allocBefore, allocAfter, reused, elapsed.Nanoseconds())
				})
			}
		})
	}
}
