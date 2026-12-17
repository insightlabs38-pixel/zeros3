package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type gf7SourceBlock = translateSourceBlock
type gf7Frame = translateFrame
type gf7Index = translateIndex

type gf7Stats = translateCompileStats

func gf7Lengths(b repDFBlock) ([]uint8, []uint8)                { return translateTokenLengths(b) }
func gf7RawBlock(raw []byte, start, end int) []byte             { return translateRawBlock(raw, start, end) }
func gf7TokenBits(t repDFToken, l, d []uint8) int               { return translateTokenBits(t, l, d) }
func gf7CatalogOf(s *repDFStream, mask uint32) translateCatalog { return translateCatalogOf(s, mask) }
func gf7CompileBlock(b repDFBlock, c translateCatalog, s *repDFStream, mask uint32) ([]byte, gf7Stats) {
	return translateCompileBlock(b, c, s, mask)
}
func gf7Compile(t *testing.T, base, target []byte, mode string, parts []repMember, emit func([]byte) [32]byte) ([]byte, []repMember, gf7Stats) {
	t.Helper()
	wire, members, stats, err := compileDeflateTranslation(t.Context(), base, target, mode, parts, emit)
	mustOK(t, err)
	return wire, members, stats
}

func gf7Build(t *testing.T, l *authLab, base, target []byte, mode string) ([32]byte, gf7Stats) {
	t.Helper()
	b, err := l.s.newPackBuilder(tierHot, newCompressor(true), 500)
	mustOK(t, err)
	defer b.Abort()
	seen := map[[32]byte]bool{}
	emit := func(data []byte) [32]byte { return gf2AddPackRecord(b, seen, data) }
	var parts []repMember
	for at := 0; at < len(base); at += gf2FrameSize {
		end := min(at+gf2FrameSize, len(base))
		parts = append(parts, repMember{Role: repStored, SHA: emit(base[at:end]), Size: int64(end - at)})
	}
	wire, _, stats := gf7Compile(t, base, target, mode, parts, emit)
	root := emit(wire)
	path, entries, err := b.Finish()
	mustOK(t, err)
	_, err = l.s.publishPack(tierHot, path, entries)
	mustOK(t, err)
	return root, stats
}

func gf7Read(s *Store, id [32]byte, start, length int) ([]byte, int64, error) {
	raw, err := s.casRead(id)
	if err != nil {
		return nil, 0, err
	}
	plan, err := parseDeflateTranslate(raw)
	if err != nil {
		return nil, 0, err
	}
	return plan.read(start, length, len(raw), s.casRead)
}

func gf7Panel(t *testing.T, name string, base, target []byte) {
	t.Helper()
	for _, mode := range []string{"direct", "token-copy", "distance-corrected"} {
		t.Run(mode, func(t *testing.T) {
			l := newAuthLab(t)
			before, cpu := time.Now(), fb13CPU()
			id, stats := gf7Build(t, l, base, target, mode)
			buildWall, buildCPU := time.Since(before).Nanoseconds(), int64(fb13CPU()-cpu)
			l.close()
			alloc, pack, _ := fb13Allocation(t, l.dir)
			l.open()
			var whole, rangeNS, work []int64
			for range 3 {
				before = time.Now()
				got, _, err := gf7Read(l.s, id, 0, len(target))
				whole = append(whole, time.Since(before).Nanoseconds())
				mustOK(t, err)
				if !bytes.Equal(got, target) {
					t.Fatal("token translation did not restore exact compressed bytes")
				}
			}
			for i := range 26 {
				n := min(4096, len(target))
				at := (len(target) - n) * i / 25
				before = time.Now()
				got, cost, err := gf7Read(l.s, id, at, n)
				rangeNS = append(rangeNS, time.Since(before).Nanoseconds())
				work = append(work, cost)
				mustOK(t, err)
				if !bytes.Equal(got, target[at:at+n]) {
					t.Fatal("translated range differs")
				}
			}
			row, err := json.Marshal(map[string]any{"family": name, "lane": mode, "allocated": alloc, "pack": pack,
				"build_wall_ns": buildWall, "build_cpu_ns": buildCPU, "whole_ns": gf0Percentiles(whole), "range_ns": gf0Percentiles(rangeNS),
				"range_decoded_record_p95": fb14Quantile(work, 95), "stats": stats, "logical": len(base) + len(target)})
			mustOK(t, err)
			fmt.Printf("GF7 %s\n", row)
		})
	}
}

func TestGF7TranslatedControl(t *testing.T) {
	raw := gf2TarFixture(t, false)
	one := gf2GzipFixture(t, raw, 1, 65<<10, "source.tar")
	two := gf2GzipFixture(t, raw, 9, 83<<10, "different.tar")
	gf7Panel(t, "compressor-settings", one, two)
	if _, err := translateReplayFrame([]byte{255, 255}, gf7Frame{Start: 0, End: 10, Header: repIRBlockMeta{Kind: repDFFixed, NTokens: 5}}, nil,
		func(int, int) ([]byte, error) { return nil, io.ErrClosedPipe }, false); err == nil {
		t.Fatal("malformed translated frame accepted")
	}
}

func TestGF7NativeTranslationPanel(t *testing.T) {
	root, families := gf0Corpus(t)
	for _, fam := range families {
		if fam.Name != "typescript-gzip" && fam.Name != "typescript-gzip-adjacent" && fam.Name != "urllib3-gzip" {
			continue
		}
		t.Run(fam.Name, func(t *testing.T) {
			b, _ := gf0ReadFixture(t, root, fam, 0)
			q, _ := gf0ReadFixture(t, root, fam, 1)
			gf7Panel(t, fam.Name, b, q)
		})
	}
}

func gf7Publish(t *testing.T, l *authLab, base, target []byte, baseManifest, targetManifest manifestV1) gf7Stats {
	t.Helper()
	b := l.s.newCASBatch()
	defer b.Abort()
	emit := func(data []byte) [32]byte {
		id, err := b.Add(data)
		mustOK(t, err)
		return id
	}
	var parts []repMember
	for _, part := range gf1NativeParts(t, base, baseManifest) {
		parts = append(parts, part.member)
	}
	wire, members, stats := gf7Compile(t, base, target, "distance-corrected", parts, emit)
	rep := repObject{Kind: repKindDeflateTranslate, Recipe: wire, Members: members, Size: int64(len(target))}
	content, err := rep.marshal()
	mustOK(t, err)
	repID := emit(content)
	mustOK(t, b.Flush())
	sum := sha256.Sum256(target)
	rec := &authRecord{SHA: sum, Size: int64(len(target)), Gen: 1, Form: authFormRep,
		Root: &repRoot{Rep: repID, ObjSHA: sum, ObjSize: int64(len(target)), ManifestUUID: targetManifest.ManifestUUID}}
	_, _, err = l.s.authProve(rec, 8)
	mustOK(t, err)
	mustOK(t, l.s.authPublish(rec))
	return stats
}

func TestGF7TranslatedAuthority(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // DF39: the fixture builds records or representations whose components are named CDC chunk ids of another object
	df44FlateSmallRecords(t)   // DF44: the fixture's blocks translate only at compress/flate's small-record prices
	raw := gf2TarFixture(t, false)
	one := gf2GzipFixture(t, raw, 1, 65<<10, "source.tar")
	two := gf2GzipFixture(t, raw, 9, 83<<10, "different.tar")
	l := newAuthLab(t)
	l.put("base", one)
	l.put("target", two)
	mustOK(t, l.s.ensureFeature(agFeature))
	stats := gf7Publish(t, l, one, two, l.man("base"), l.man("target"))
	if stats.PlannedBlocks == 0 {
		t.Fatal("authority fixture did not translate a block")
	}
	mustOK(t, l.s.DeleteObject("b", "base"))
	delete(l.want, "base")
	_, err := l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	l.close()
	l.open()
	if !slices.Contains(l.s.formatSnapshot().Features, deflateTranslateFeature) {
		t.Fatal("missing translation capability")
	}
	if old := os.Getenv("ZEROS3_GF2_OLD_BINARY"); old != "" {
		l.close()
		out, stderr, status := runZeros3CLI(t, old, "verify", "-store", l.dir, "-deep")
		if status == 0 || !strings.Contains(out+stderr, deflateTranslateFeature) {
			t.Fatalf("older reader did not refuse translated authority: %d %s %s", status, out, stderr)
		}
		l.open()
	}
	l.exact("translated source survived pruning")
	l.verifyOK("translated exact authority")
	var wire bytes.Buffer
	sum := sha256.Sum256(two)
	caps := l.s.AuthorityCaps()
	caps.Features = slices.DeleteFunc(caps.Features, func(feature string) bool { return feature == deflateTranslateFeature })
	if err := l.s.ExportAuthorityClosureFor(sum, caps, nil, &wire); !errors.Is(err, errAuthTransferUnsupported) || wire.Len() != 0 {
		t.Fatalf("negotiated translation without its feature: %v, %d bytes", err, wire.Len())
	}
	mustOK(t, l.s.ExportAuthorityClosureFor(sum, l.s.AuthorityCaps(), nil, &wire))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(&wire))
	dst.put("target", two)
	dst.exact("imported translated authority")
	dst.verifyOK("imported translated authority")

	entries, err := l.s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	snapshot := snapshotDescriptorV1{
		SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
		CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries,
	}
	mustOK(t, l.s.publishSnapshot(snapshot))
	var bundle bytes.Buffer
	_, err = l.s.exportBundle(snapshot.SnapshotID, &bundle, true)
	mustOK(t, err)
	ordinary := newAuthLab(t)
	_, err = ordinary.s.importBundle(&bundle)
	mustOK(t, err)
	imported, err := ordinary.s.readSnapshot(snapshot.SnapshotID)
	mustOK(t, err)
	if len(imported.Entries) != 1 || imported.Entries[0].Key != "target" {
		t.Fatal("legacy bundle lost the translated snapshot entry")
	}
	entry := imported.Entries[0]
	digest, err := decodeHexSHA256(entry.ManifestSHA256)
	mustOK(t, err)
	manifest, err := ordinary.s.readVerifiedManifest(entry.ManifestUUID, digest)
	mustOK(t, err)
	if got := repReadAll(t, ordinary.s, manifest, byteRange{0, manifest.TotalLength - 1}); !bytes.Equal(got, two) {
		t.Fatal("legacy bundle changed translated bytes")
	}
	ordinary.verifyOK("legacy translated snapshot bundle")
	mustOK(t, l.s.deleteSnapshot(snapshot.SnapshotID))
	_, err = l.s.AuthorityRevertAll()
	mustOK(t, err)
	if slices.Contains(l.s.formatSnapshot().Features, deflateTranslateFeature) {
		t.Fatal("translation format fence remained after revert")
	}
	l.close()
	l.open()
	l.exact("translated body reverted to ordinary bytes")
	l.verifyOK("translated body reverted to ordinary bytes")
}

func TestGF7SignedAuthorityPanel(t *testing.T) {
	root, families := gf0Corpus(t)
	for _, fam := range families {
		if fam.Name != "typescript-gzip" && fam.Name != "typescript-gzip-adjacent" && fam.Name != "urllib3-gzip" {
			continue
		}
		t.Run(fam.Name, func(t *testing.T) {
			base, _ := gf0ReadFixture(t, root, fam, 0)
			target, _ := gf0ReadFixture(t, root, fam, 1)
			for _, lane := range []string{"archive", "translate"} {
				t.Run(lane, func(t *testing.T) {
					l := newAuthLab(t)
					l.s.writeBinaryManifests = true
					l.put("base", base)
					l.put("target", target)
					_, err := l.s.finishAuthorityArchive(t.Context(), 0)
					mustOK(t, err)
					mustOK(t, l.s.ensureFeature(agFeature))
					c, now := fb13CPU(), time.Now()
					var stats gf7Stats
					if lane == "translate" {
						stats = gf7Publish(t, l, base, target, l.man("base"), l.man("target"))
					} else {
						_, err = l.s.AuthorityOptimize(t.Context(), OptimizePolicy{
							AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
							Profile:    "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true,
						})
						mustOK(t, err)
					}
					build, wall := int64(fb13CPU()-c), time.Since(now).Nanoseconds()
					_, err = l.s.finishAuthorityArchive(t.Context(), 0)
					mustOK(t, err)
					l.close()
					total, pack, _ := fb13Allocation(t, l.dir)
					l.open()
					get := gf2SignedReader(t, l)
					var whole, small []int64
					for i := range 8 {
						now = time.Now()
						raw := get("target", 0, 0)
						whole = append(whole, time.Since(now).Nanoseconds())
						if !bytes.Equal(raw, target) {
							t.Fatal("signed translated whole differs")
						}
						for j := range 6 {
							off := (len(target) - 4096) * (i*6 + j) / 47
							now = time.Now()
							raw = get("target", off, 4096)
							small = append(small, time.Since(now).Nanoseconds())
							if !bytes.Equal(raw, target[off:off+4096]) {
								t.Fatal("signed translated range differs")
							}
						}
					}
					l.verifyOK("native signed translation")
					row, err := json.Marshal(map[string]any{"family": fam.Name, "lane": lane, "allocated": total, "pack": pack,
						"plan_cpu_ns": build, "plan_wall_ns": wall, "whole_ns": gf0Percentiles(whole), "range_ns": gf0Percentiles(small), "stats": stats})
					mustOK(t, err)
					fmt.Printf("GF7AUTH %s\n", row)
				})
			}
		})
	}
}

func gf7CrashChild(t *testing.T, dir string) {
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	l := &authLab{t: t, s: s, dir: dir}
	base, target := l.man("base"), l.man("target")
	b := l.read("base", byteRange{0, base.TotalLength - 1})
	v := l.read("target", byteRange{0, target.TotalLength - 1})
	gf7Publish(t, l, b, v, base, target)
}

func TestGF7PublicationCuts(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: counts publication boundaries of a cut matrix; the hook's commit adds its own record publication
	raw := gf2TarFixture(t, false)
	src := newAuthLab(t)
	src.put("base", gf2GzipFixture(t, raw, 1, 65<<10, "source.tar"))
	src.put("target", gf2GzipFixture(t, raw, 9, 83<<10, "changed.tar"))
	mustOK(t, src.s.ensureFeature(agFeature))
	src.close()
	for _, point := range []string{hookCASAfterFlush, hookAuthAfterFormat, hookAuthPublished} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(src.dir)))
			if err := os.Remove(filepath.Join(dir, "LOCK")); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if !runKilled(t, "gf7-translate", dir, point, 1) {
				t.Fatal("publication fence was not reached")
			}
			l := &authLab{t: t, dir: dir, want: src.want}
			l.open()
			defer l.close()
			l.exact("translation process cut")
			rec, err := l.s.authLoad(sha256.Sum256(l.want["target"]))
			mustOK(t, err)
			if (rec != nil) != (point == hookAuthPublished) {
				t.Fatal("unexpected translated publication boundary")
			}
			if rec == nil {
				gf7Publish(t, l, l.want["base"], l.want["target"], l.man("base"), l.man("target"))
			}
			_, err = l.s.finishAuthorityArchive(t.Context(), 0)
			mustOK(t, err)
			l.exact("translated publication retry")
			l.verifyOK("translated publication retry")
		})
	}
}

func FuzzGF7TranslatedFrame(f *testing.F) {
	// A fixed block containing five eight-bit literals is exactly 50 bits.
	f.Add([]byte{10, 1, 1, 1, 1, 1}, uint16(49), false)
	f.Add([]byte{2, 12}, uint16(15), false)
	f.Add([]byte{3, 0, 0, 7}, uint16(15), true)
	f.Fuzz(func(t *testing.T, wire []byte, bitLength uint16, corrected bool) {
		if len(wire) > 4096 {
			t.Skip()
		}
		end := int(bitLength)%32768 + 1
		header := repIRBlockMeta{Kind: repDFFixed, NTokens: 5, Final: true}
		repDFinitFixed()
		tables := []gf7SourceBlock{{repDFfixedLitL, repDFfixedDstL}}
		load := func(start, n int) ([]byte, error) {
			if start < 0 || n < 1 || start+n > 256 {
				return nil, errDeflateTranslate
			}
			return make([]byte, n), nil
		}
		got, err := translateReplayFrame(wire, gf7Frame{Start: 0, End: end, Header: header}, tables, load, corrected)
		if err == nil && len(got) != (end+7)/8 {
			t.Fatal("unexpected translated frame length")
		}
	})
}
