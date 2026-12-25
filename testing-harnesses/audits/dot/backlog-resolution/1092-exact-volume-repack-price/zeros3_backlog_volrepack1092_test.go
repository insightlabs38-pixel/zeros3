package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type volRecipeHead1092 struct {
	Volume                  string
	Gen                     uint64
	Commit, Plain, Original [32]byte
	PlainSize, OriginalSize int64
}

func frame1092(out, b []byte) []byte { return append(binary.AppendUvarint(out, uint64(len(b))), b...) }
func recipe1092(h volRecipeHead1092, head, tail, skel []byte, units [][]byte) ([]byte, error) {
	j, e := json.Marshal(h)
	if e != nil {
		return nil, e
	}
	out := frame1092([]byte("VR85"), j)
	for _, b := range [][]byte{head, tail, skel} {
		out = frame1092(out, b)
	}
	out = binary.AppendUvarint(out, uint64(len(units)))
	for _, b := range units {
		out = frame1092(out, b)
	}
	return out, nil
}
func openRecipe1092(raw []byte) (h volRecipeHead1092, head, tail, skel []byte, units [][]byte, e error) {
	if len(raw) < 4 || string(raw[:4]) != "VR85" {
		e = fmt.Errorf("marker")
		return
	}
	raw = raw[4:]
	take := func(max uint64) ([]byte, error) {
		n, k := binary.Uvarint(raw)
		if k <= 0 || n > max || n > uint64(len(raw)-k) {
			return nil, fmt.Errorf("frame bound")
		}
		b := raw[k : k+int(n)]
		raw = raw[k+int(n):]
		return b, nil
	}
	var b []byte
	if b, e = take(4096); e != nil {
		return
	}
	if e = json.Unmarshal(b, &h); e != nil {
		return
	}
	if head, e = take(64 << 10); e != nil {
		return
	}
	if tail, e = take(8); e != nil || len(tail) != 8 {
		e = fmt.Errorf("tail")
		return
	}
	if skel, e = take(16 << 20); e != nil {
		return
	}
	n, k := binary.Uvarint(raw)
	if k <= 0 || n > 65536 {
		e = fmt.Errorf("unit count")
		return
	}
	raw = raw[k:]
	units = make([][]byte, n)
	for i := range units {
		if units[i], e = take(1 << 20); e != nil {
			return
		}
	}
	if len(raw) != 0 {
		e = fmt.Errorf("trailing")
	}
	return
}
func TestBacklogVolRepack1092(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1092_ROOT")
	source := filepath.Join(w, "ext94/exact-image-cache")
	names := []string{"imageA", "a1"}
	orig := []string{"42968347bca79bde31168c69c39a985434b050832095d648faa94ba2ad16e833", "8186dd249f2c46eb3ba10ca386fbb8dc38b1716b4d291e90c43ff30735c45bf5"}
	plain := []string{"4a776fc04c94d49afdbd211d4812a02dc6ad2f3c993e5e3f0adc22bf57791896", "31ac35296a15f84ca95bebf89092ea869c9823accf3c749c07410c91387ea2ba"}
	const size = int64(96 << 20)
	measure := func(dir string) int64 {
		var sum int64
		if e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				f, e := d.Info()
				if e != nil {
					return e
				}
				sum += f.Size()
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
		return sum
	}
	open := func(i int) (*os.File, int64) {
		f, e := os.Open(filepath.Join(source, names[i]+".ext4.gz"))
		if e != nil {
			t.Fatal(e)
		}
		fi, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		if _, e = io.Copy(h, f); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != orig[i] {
			t.Fatal("compressed original", e)
		}
		f.Seek(0, 0)
		return f, fi.Size()
	}
	var baseline, baselinePre int64
	var baselineTime time.Duration
	t.Run("ordinary", func(t *testing.T) {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		at := time.Now()
		for i, name := range names {
			f, n := open(i)
			want, e := decodeHexSHA256(orig[i])
			if e != nil {
				t.Fatal(e)
			}
			ad, e := s.space.admit(dir, n)
			if e != nil {
				t.Fatal(e)
			}
			ing, e := s.ingestStream(ad.wrap(f), true, ingestOptions{size: n, expected: &xdBaseRef{SHA: want, Size: n}})
			if e == nil {
				_, e = s.commitIngested("b", name, ing, "application/gzip", nil, putCondition{})
			}
			ad.release()
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
		}
		s.Close()
		if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
			t.Fatal(e)
		}
		baselinePre = measure(dir)
		settled, e := repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01})
		if e != nil {
			t.Fatal("ordinary explicit repack", e)
		}
		baseline = measure(dir)
		t.Logf("volrepack1092 ordinary_before=%d after=%d report=%+v", baselinePre, baseline, settled)
		baselineTime = time.Since(at)
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		for i, name := range names {
			_, b, e := s.GetObject("b", name)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != orig[i] {
				t.Fatal("ordinary proof", e)
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("ordinary deep", v, e)
		}
	})
	if baseline == 0 {
		t.Fatal("ordinary arm incomplete")
	}
	t.Run("volume", func(t *testing.T) {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		defer func() {
			if s != nil {
				s.Close()
			}
		}()
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		var r *VolumeRoot
		var recipeSizes [2]int
		var encode, build time.Duration
		var originalSizes [2]int64
		for i, name := range names {
			f, n := open(i)
			originalSizes[i] = n
			gz, e := gzip.NewReader(f)
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			tee := io.TeeReader(gz, h)
			at := time.Now()
			if i == 0 {
				r, e = s.VolumeImport(tee, size, VolumeGeometry{Block: 4096})
				if e != nil {
					t.Fatal(e)
				}
			} else {
				old, e := s.VolumeOpenReader(r.Volume, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				wr, e := s.VolumeOpenWriter(r.Volume, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				a, b := make([]byte, 1<<20), make([]byte, 1<<20)
				for off := int64(0); off < size; off += int64(len(a)) {
					if n, e := old.ReadAt(a, off); e != nil || n != len(a) {
						t.Fatal(e, n)
					}
					if _, e = io.ReadFull(tee, b); e != nil {
						t.Fatal(e)
					}
					for j := 0; j < len(a); j += 4096 {
						if !bytes.Equal(a[j:j+4096], b[j:j+4096]) {
							if n, e := wr.WriteAt(b[j:j+4096], off+int64(j)); e != nil || n != 4096 {
								t.Fatal(e, n)
							}
						}
					}
				}
				old.Close()
				r, e = wr.Commit()
				wr.Close()
				if e != nil {
					t.Fatal(e)
				}
			}
			var end [1]byte
			if n, e := tee.Read(end[:]); n != 0 || e != io.EOF {
				t.Fatal("gzip complete", n, e)
			}
			gz.Close()
			if fmt.Sprintf("%x", h.Sum(nil)) != plain[i] {
				t.Fatal("plain oracle")
			}
			build += time.Since(at)
			f.Seek(0, 0)
			head, e := repDFGzipHeader(f)
			if e != nil {
				t.Fatal(e)
			}
			tail := make([]byte, 8)
			if _, e = f.ReadAt(tail, n-8); e != nil {
				t.Fatal(e)
			}
			sink := &realSink1057{sha: sha256.New()}
			at = time.Now()
			stat, rest, e := repIREncodeStream(io.NewSectionReader(f, int64(len(head)), n-int64(len(head))-8), repIRStreamConfig{Target: 64 << 10, Profile: repIRAutoProfile, Mode: "fast", Workers: 1, ProbeFirst: 1, ProbeEvery: 256}, sink)
			f.Close()
			if e != nil || len(rest) != 0 || sink.n != size || fmt.Sprintf("%x", sink.sha.Sum(nil)) != plain[i] {
				t.Fatal("IR", e, sink.n)
			}
			encode += time.Since(at)
			o, e := decodeHexSHA256(orig[i])
			if e != nil {
				t.Fatal(e)
			}
			pd, e := decodeHexSHA256(plain[i])
			if e != nil {
				t.Fatal(e)
			}
			rh := volRecipeHead1092{r.Volume, r.Gen, r.Commitment(), pd, o, size, n}
			raw, e := recipe1092(rh, head, tail, stat.Skeleton, sink.units)
			if e != nil {
				t.Fatal(e)
			}
			recipeSizes[i] = len(raw)
			if _, e = s.PutObject("b", name, raw, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
		}
		entries, e := s.captureSnapshotEntries("b", "")
		if e != nil {
			t.Fatal(e)
		}
		id := newUUIDv7()
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
			t.Fatal(e)
		}
		for _, name := range names {
			if e = s.DeleteObject("b", name); e != nil {
				t.Fatal(e)
			}
		}
		s.Close()
		s = nil
		if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
			t.Fatal(e)
		}
		before := measure(dir)
		settled, e := repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01})
		if e != nil {
			t.Fatal("volume explicit repack", e)
		}
		physical := measure(dir)
		t.Logf("volrepack1092 volume_before=%d after=%d report=%+v", before, physical, settled)
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		var replayNs [2]int64
		for i, name := range names {
			sf, e := s.SnapshotOpenFile(id, name)
			if e != nil {
				t.Fatal(e)
			}
			raw := make([]byte, sf.Size)
			if n, e := sf.ReadAt(raw, 0); e != nil || n != len(raw) {
				t.Fatal("recipe read", n, e)
			}
			h, head, tail, skel, units, e := openRecipe1092(raw)
			if e != nil || h.PlainSize != size || h.OriginalSize != originalSizes[i] {
				t.Fatal("recipe", e)
			}
			vr, e := s.VolumeOpenReader(h.Volume, h.Gen)
			if e != nil || vr.root.Commitment() != h.Commit {
				t.Fatal("generation identity", e)
			}
			at := time.Now()
			pd := &realCount1057{h: sha256.New()}
			out := &realCount1057{h: sha256.New()}
			out.Write(head)
			stream := io.TeeReader(io.NewSectionReader(vr, 0, h.PlainSize), pd)
			e = repIRReconstructStream(out, skel, func(i int) ([]byte, error) {
				if i < 0 || i >= len(units) {
					return nil, fmt.Errorf("unit")
				}
				return units[i], nil
			}, stream, repIRStreamDecodeOptions{Workers: 1})
			vr.Close()
			if e != nil {
				t.Fatal("replay", e)
			}
			out.Write(tail)
			replayNs[i] = time.Since(at).Nanoseconds()
			if pd.n != h.PlainSize || [32]byte(pd.h.Sum(nil)) != h.Plain || out.n != h.OriginalSize || [32]byte(out.h.Sum(nil)) != h.Original || fmt.Sprintf("%x", out.h.Sum(nil)) != orig[i] {
				t.Fatal("exact replay root")
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("volume deep", v, e)
		}
		t.Logf("volrepack1092 ordinary_settled=%d ordinary_ns=%d volume_recipe_settled=%d original_sizes=%v recipe_sizes=%v volume_stage_ns=%d recipe_encode_ns=%d replay_ns=%v", baseline, baselineTime.Nanoseconds(), physical, originalSizes, recipeSizes, build.Nanoseconds(), encode.Nanoseconds(), replayNs)
	})
}
