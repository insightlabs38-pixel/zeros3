//go:build linux

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func df10Fixture(t *testing.T, name string) []byte {
	t.Helper()
	wire, err := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_DF10_CONFIRM"), name))
	mustOK(t, err)
	data, err := os.ReadFile("testing-harnesses/deep-frontier/DF10/fixtures.tsv")
	mustOK(t, err)
	for line := range strings.SplitSeq(string(data), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 7 || f[2] != name {
			continue
		}
		if fmt.Sprint(len(wire)) != f[3] || fmt.Sprintf("%x", sha256.Sum256(wire)) != f[4] {
			t.Fatal("wrong compressed fixture")
		}
		r, err := gzip.NewReader(bytes.NewReader(wire))
		mustOK(t, err)
		h := sha256.New()
		_, err = io.Copy(h, r)
		mustOK(t, err)
		mustOK(t, r.Close())
		if hex.EncodeToString(h.Sum(nil)) != f[5] {
			t.Fatal("wrong independent plaintext digest")
		}
		return wire
	}
	t.Fatalf("unregistered fixture %s", name)
	return nil
}

// Warm data pages separately from codec state and read timing.
func df10WarmFiles(t *testing.T, root string) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || (filepath.Ext(path) != ".pack" && !strings.Contains(path, "/chunks/")) {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(io.Discard, f)
		return err
	})
	mustOK(t, err)
}

func TestDF10Confirmation(t *testing.T) {
	if os.Getenv("ZEROS3_DF10_CONFIRM") == "" {
		t.Skip("set ZEROS3_DF10_CONFIRM")
	}
	families := []string{"maps", "readline"}
	reverse := os.Getenv("ZEROS3_DF10_REVERSE") == "1"
	if reverse {
		slices.Reverse(families)
	}
	for _, family := range families {
		t.Run(family, func(t *testing.T) {
			names := map[string][]string{"maps": {"maps_3.4.1.tar.gz", "maps_3.4.2.tar.gz"}, "readline": {"readline-8.1.tar.gz", "readline-8.2.tar.gz"}}[family]
			objects := make([]df0Object, len(names))
			for i, n := range names {
				objects[i] = df0Object{key: fmt.Sprintf("version/%02d", i), raw: df10Fixture(t, n)}
			}
			l := df10Seed(t, family, "archive", objects)
			info := df10ArchiveGeometry(t, l, objects[1])
			info["family"] = family
			df0Log(t, "DF10_ARCHIVE_GEOMETRY", info)
			if info["kind"] != repKindGzip || info["units"] == nil {
				t.Fatal("archive optimizer did not select a seekable gzip authority")
			}
			alloc, packs, _ := fb13Allocation(t, l.dir)
			for round := range 2 {
				arms := []string{"legacy", "legacy-sequential", "optimized", "optimized-sequential"}
				backward := reverse != (round == 1)
				if backward {
					slices.Reverse(arms)
				}
				for _, mode := range arms {
					df10Schedule(t, mode)
					wholeOnly := strings.HasSuffix(mode, "-sequential")
					for _, class := range []string{"range4", "range64", "whole"} {
						if wholeOnly && class != "whole" {
							continue
						}
						n := 24
						if class == "whole" {
							n = 4
						}
						q := df10ClassTrace(objects, class, n, false)
						if backward {
							slices.Reverse(q)
						}
						df10WarmFiles(t, l.dir)
						runtime.GC()
						row := df10Signed(t, l, objects, q, 1, true)
						row["family"], row["mode"], row["round"], row["class"], row["regime"] = family, mode, round, class, "warm"
						df0Log(t, "DF10_CONFIRM", row)
						if round != 0 {
							continue
						}
						coldN := 8
						if class == "whole" {
							coldN = 4
						}
						q = df10ClassTrace(objects, class, coldN, false)
						if reverse {
							slices.Reverse(q)
						}
						for i, sample := range q {
							l.close()
							eviction := df0DropPages(t, l.dir)
							l.open()
							runtime.GC()
							row := df10Signed(t, l, objects, []df10Query{sample}, 1, true)
							row["family"], row["mode"], row["round"], row["class"], row["regime"] = family, mode, round, class, "cold"
							row["iteration"], row["eviction"] = i, eviction
							df0Log(t, "DF10_CONFIRM", row)
						}
					}
					if !wholeOnly {
						q := df10ClassTrace(objects, "range4", 16, true)
						large := df10ClassTrace(objects, "range64", 8, true)
						whole := df10ClassTrace(objects, "whole", 4, true)
						q = append(q, large...)
						q = append(q, whole...)
						if backward {
							slices.Reverse(q)
						}
						df10WarmFiles(t, l.dir)
						runtime.GC()
						row := df10Signed(t, l, objects, q, 4, true)
						row["family"], row["mode"], row["round"], row["class"], row["regime"] = family, mode, round, "distinct-mixed", "warm"
						df0Log(t, "DF10_CONFIRM", row)
					}
				}
			}
			l.verifyOK("DF10 confirmation unchanged and exact")
			actual, apacks, _ := fb13Allocation(t, l.dir)
			if actual != alloc || apacks != packs {
				t.Fatalf("read-only comparison changed physical records: %d/%d to %d/%d", alloc, packs, actual, apacks)
			}
			if old := os.Getenv("ZEROS3_DF10_OLD"); old != "" {
				l.close()
				_, errOut, exit := runZeros3CLI(t, old, "verify", "-deep", "-store", l.dir)
				if exit != 0 {
					t.Fatalf("incumbent reader %d: %s", exit, errOut)
				}
				df0Log(t, "DF10_OLD_READER", map[string]any{"family": family, "status": exit})
			}
		})
	}
}

type df10StreamWriter struct {
	w      *repDFStreamWriter
	stored []byte
}

func (h *df10StreamWriter) BeginBlock(b *repDFBlock) error {
	h.stored = h.stored[:0]
	return h.w.Begin(b)
}
func (h *df10StreamWriter) Token(t repDFToken) error  { return h.w.Token(t) }
func (h *df10StreamWriter) StoredData(p []byte) error { h.stored = append(h.stored, p...); return nil }
func (h *df10StreamWriter) EndBlock(b *repDFBlock, _ int) error {
	if b.Kind == repDFStored {
		return h.w.Stored(b, h.stored)
	}
	return h.w.End()
}
func TestDF10LargeStreamingControl(t *testing.T) {
	if os.Getenv("ZEROS3_DF10_CONFIRM") == "" {
		t.Skip("set ZEROS3_DF10_CONFIRM")
	}
	wire := df10Fixture(t, "bash-5.2.tar.gz")
	if len(wire) <= bitPatchMaxObject {
		t.Fatal("large fixture never hit GF7 cap")
	}
	if _, _, err := splitTranslationGzip(wire); err == nil {
		t.Fatal("GF7 unexpectedly accepted an overcap object")
	}
	head, err := gzipHeaderLen(wire)
	mustOK(t, err)
	digest := sha256.New()
	digest.Write(wire[:head])
	w := repDFNewStreamWriter(digest)
	h := &df10StreamWriter{w: w}
	r, err := repDFStreamParse(bytes.NewReader(wire[head:len(wire)-8]), repDFNewWindow(32<<10), h, repDFOptions{})
	mustOK(t, err)
	mustOK(t, w.Finish(r.TailPadBits, r.TailPadLen))
	digest.Write(wire[len(wire)-8:])
	if r.Consumed != int64(len(wire)-head-8) || !bytes.Equal(digest.Sum(nil), shaWire(wire)) {
		t.Fatal("stream re-emission differs")
	}
	df0Log(t, "DF10_LARGE_STREAM", map[string]any{"wire": len(wire), "plain": r.Plain, "blocks": r.Blocks, "tokens": r.Tokens, "window": 32768})
}
func shaWire(wire []byte) []byte { h := sha256.Sum256(wire); return h[:] }

func FuzzDF10BucketReplay(f *testing.F) {
	plain := bytes.Repeat([]byte("aabc abcd xx"), 24)
	for _, p := range repIRProfiles {
		data, err := repIRnewPredictor(plain, p.ID).encodeUnit([]repIRRun{{Lits: uint32(len(plain))}}, 0, len(plain), nil)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data, plain, uint16(0))
		matchPlain := bytes.Repeat([]byte("x"), 259)
		rare, err := repIRnewPredictor(matchPlain, p.ID).encodeUnit([]repIRRun{{Lits: 1, M: repDFMatch(284, 31, 0, 0)}}, 0, len(matchPlain), nil)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(rare, matchPlain, uint16(0))
	}
	f.Fuzz(func(t *testing.T, data, plain []byte, startBound uint16) {
		if len(data) > 4096 || len(plain) > 16384 {
			return
		}
		start := int(startBound) % (len(plain) + 1)
		want, a := repIRnewPredictor(plain, 0).decodeUnitMode(data, start, len(plain)-start, false)
		got, b := repIRnewPredictor(plain, 0).decodeUnitMode(data, start, len(plain)-start, true)
		if (a == nil) != (b == nil) || (a != nil && a.Error() != b.Error()) || !slices.Equal(want, got) {
			t.Fatalf("old %v/%v new %v/%v", len(want), a, len(got), b)
		}
	})
}
