package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeArrowProofTransport3890(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		Offset, Length int64
		SHA            string
	}
	type query struct {
		Group, Cols int
		Ranges      []span
	}
	type source struct {
		File, SourceSHA string
		Size            int64
		FooterRanges    []span
		Queries         []query
	}
	var files []source
	// JSON names with underscores bind explicitly through an intermediate receipt.
	var receipt []struct {
		File         string
		SourceSHA    string `json:"source_sha"`
		Size         int64
		FooterRanges []span `json:"footer_ranges"`
		Queries      []query
	}
	data, e := os.ReadFile("/tmp/zs-resume/studies/3887/out/result.json")
	must(e)
	must(json.Unmarshal(data, &receipt))
	for _, v := range receipt {
		files = append(files, source{v.File, v.SourceSHA, v.Size, v.FooterRanges, v.Queries})
	}
	var pins []struct{ Name, Path, SHA string }
	data, e = os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(data, &pins))
	if len(files) != 5 || len(pins) != 5 {
		t.Fatal("actual sources")
	}
	outdir := os.Getenv("ZS3888_OUT")
	if outdir == "" {
		t.Fatal("receipt output directory required")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	var totalProof, totalSelected int64
	var totalCompressed [2]int64
	var footerCompressed [2]int64
	var selectedCompressed [2]int64
	var encodeTime, decodeTime [2]time.Duration
	for fi, src := range files {
		pin := pins[fi]
		if src.File != pin.Name || src.SourceSHA != pin.SHA {
			t.Fatal("source binding")
		}
		raw, e := os.ReadFile(pin.Path)
		must(e)
		if int64(len(raw)) != src.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != src.SourceSHA {
			t.Fatal("source bytes")
		}
		dir := t.TempDir()
		must(os.WriteFile(filepath.Join(dir, "source.parquet"), raw, 0600))
		w, e := s.fileTreeNew()
		must(e)
		_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
		must(e)
		root, e := w.Commit()
		must(e)
		must(w.Close())
		must(os.RemoveAll(dir))
		raw = nil
		// Root and exact physical scope are independently specified for each envelope.
		type envelope struct {
			ranges []span
			q      []FileTreeProofRange
			wire   []byte
			output int64
		}
		all := [][]span{src.FooterRanges}
		for _, q := range src.Queries {
			all = append(all, q.Ranges)
		}
		var frames []envelope
		var proofBytes, selected int64
		for _, ranges := range all {
			a := envelope{ranges: ranges}
			for _, r := range ranges {
				a.q = append(a.q, FileTreeProofRange{"/source.parquet", r.Offset, r.Length})
				a.output += r.Length
			}
			a.wire, e = s.FileTreeRangeProof(root.Tree, root.Gen, a.q, 64<<20, a.output)
			must(e)
			for j, level := range []int{1, 3} {
				started := time.Now()
				var packed bytes.Buffer
				z, e := zlib.NewWriterLevel(&packed, level)
				must(e)
				_, e = z.Write(a.wire)
				must(e)
				must(z.Close())
				encodeTime[j] += time.Since(started)
				started = time.Now()
				zr, e := zlib.NewReader(bytes.NewReader(packed.Bytes()))
				must(e)
				restored, e := io.ReadAll(io.LimitReader(zr, int64(len(a.wire))+1))
				must(e)
				must(zr.Close())
				if !bytes.Equal(restored, a.wire) {
					t.Fatal("exact expanded native proof")
				}
				decodeTime[j] += time.Since(started)
				totalCompressed[j] += int64(packed.Len())
				if len(frames) == 0 {
					footerCompressed[j] += int64(packed.Len())
				} else {
					selectedCompressed[j] += int64(packed.Len())
				}
			}
			proofBytes += int64(len(a.wire))
			selected += a.output
			frames = append(frames, a)
		}
		must(s.FileTreeDelete(root.Tree))
		// Independent receiver after source retirement; only range outputs are delivered.
		for qi, a := range frames {
			got, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.Commitment(), a.q, a.wire, int64(len(a.wire)), a.output)
			must(e)
			if len(got) != len(a.ranges) {
				t.Fatal("result count")
			}
			for ri, v := range got {
				r := a.ranges[ri]
				if !v.Found || int64(len(v.Data)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != r.SHA {
					t.Fatal("actual verified bytes", fi, qi, ri)
				}
				must(os.WriteFile(filepath.Join(outdir, fmt.Sprintf("%d-%d-%d.bin", fi, qi, ri)), v.Data, 0600))
			}
		}
		t.Logf("actual file=%s envelopes=%d selected=%d completeNativeProofWire=%d sourceRetired=true", src.File, len(frames), selected, proofBytes)
		totalProof += proofBytes
		totalSelected += selected
	}
	t.Logf("actual five sources selected=%d completeNativeProofWire=%d", totalSelected, totalProof)
	t.Logf("actual generic zlib proof level1/3 compressed totals=%v footer=%v selected=%v encode=%v decode=%v; byte framing not part of native format", totalCompressed, footerCompressed, selectedCompressed, encodeTime, decodeTime)
}
