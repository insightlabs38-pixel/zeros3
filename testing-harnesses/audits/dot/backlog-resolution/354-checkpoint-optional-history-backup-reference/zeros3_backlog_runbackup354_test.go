package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type b354Version struct {
	id, uuid, etag string
	sum            [32]byte
	size           int64
	seq            uint64
}
type b354Root struct {
	key     string
	current string
	sum     [32]byte
	body    []byte
	history []b354Version
}

func b354Inventory(t *testing.T, s *Store, keys []string, expected map[string][]byte) []b354Root {
	t.Helper()
	var out []b354Root
	for _, key := range keys {
		hist, cur, e := s.ListVersions("b", key)
		if e != nil || cur == nil {
			t.Fatal("actual live history", key, e)
		}
		r := b354Root{key: key, current: cur.manifestUUID, sum: cur.manifestSHA256, body: bytes.Clone(expected[key])}
		for _, v := range hist {
			r.history = append(r.history, b354Version{v.versionID, v.manifestUUID, v.etag, v.manifestSHA256, v.size, v.seq})
		}
		_, sm, e := s.headServed("b", key)
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.readServedRange(sm, 0, cur.size)
		if e != nil || !bytes.Equal(got, r.body) {
			t.Fatal("exact actual current body", key, e)
		}
		out = append(out, r)
	}
	return out
}

type b354File struct {
	name string
	sha  [32]byte
	size int64
}
type b354Image struct {
	checkpoint      b354File
	files           []b354File
	tailAt, logical int64
	dst             string
	roots           []b354Root
	seq             uint64
}

func b354Put(t *testing.T, cas, name string, b []byte) (b354File, int64) {
	t.Helper()
	h := sha256.Sum256(b)
	p := filepath.Join(cas, hex.EncodeToString(h[:]))
	saved := int64(0)
	if old, e := os.ReadFile(p); e == nil {
		if !bytes.Equal(old, b) {
			t.Fatal("local immutable blob mismatch")
		}
	} else if os.IsNotExist(e) {
		if e = os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
		saved = int64(len(b))
	} else {
		t.Fatal(e)
	}
	return b354File{name, h, int64(len(b))}, saved
}
func b354Capture(t *testing.T, src, dst, cas string, roots []b354Root, seq uint64) (b354Image, int64, int64, int) {
	t.Helper()
	j := filepath.Join(src, "journal")
	format, e := readStoreFormat(src)
	if e != nil {
		t.Fatal(e)
	}
	st, e := loadSealState(j, format.StoreID)
	if e != nil || st == nil {
		t.Fatal("native verified descriptor", e)
	}
	im := b354Image{tailAt: st.desc.End, dst: dst, roots: roots, seq: seq}
	var all, newBytes int64
	var reused int
	add := func(name string, b []byte) {
		f, n := b354Put(t, cas, name, b)
		im.files = append(im.files, f)
		all += f.size
		newBytes += n
		if n == 0 && f.size > 0 {
			reused++
		}
	}
	d, e := os.ReadFile(filepath.Join(j, journalSealDesc))
	if e != nil {
		t.Fatal(e)
	}
	add("journal/"+journalSealDesc, d)
	for _, seg := range st.segs {
		b, e := os.ReadFile(seg.path)
		if e != nil || int64(len(b)) != seg.meta.Size || sha256.Sum256(b) != seg.meta.SHA {
			t.Fatal("exact native segment", e)
		}
		add("journal/"+journalHistoryDir+"/"+seg.meta.name(), b)
	}
	f, e := os.Open(filepath.Join(j, "visibility.log"))
	if e != nil {
		t.Fatal(e)
	}
	fi, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	im.logical = fi.Size()
	if im.logical < im.tailAt {
		t.Fatal("native tail geometry")
	}
	tail, e := io.ReadAll(io.NewSectionReader(f, im.tailAt, im.logical-im.tailAt))
	f.Close()
	if e != nil || int64(len(tail)) != im.logical-im.tailAt {
		t.Fatal(e)
	}
	add("journal/visibility.log", tail)
	if b, e := os.ReadFile(filepath.Join(j, journalWatermarkName)); e == nil {
		add("journal/"+journalWatermarkName, b)
	} else if !os.IsNotExist(e) {
		t.Fatal(e)
	}
	cp, e := os.ReadFile(filepath.Join(j, nsGenName))
	if e != nil {
		t.Fatal("actual published checkpoint", e)
	}
	im.checkpoint, _ = b354Put(t, cas, "journal/"+nsGenName, cp)
	t.Logf("generation=%d optional_checkpoint_bytes=%d", st.desc.Generation, len(cp))

	// Nonjournal files: normal native handoff inventory, copied exactly outside
	// the measured metadata experiment. Derived namespace checkpoints are not
	// copied: restore must replay the real history and tail.
	files, dirs, links, e := handoffList(src, false)
	if e != nil || len(links) != 0 {
		t.Fatal(e)
	}
	if e = os.MkdirAll(dst, 0700); e != nil {
		t.Fatal(e)
	}
	for _, d := range dirs {
		if e = os.MkdirAll(filepath.Join(dst, d), 0700); e != nil {
			t.Fatal(e)
		}
	}
	for _, f := range files {
		switch f.rel {
		case "journal/" + journalSealDesc, "journal/visibility.log", "journal/" + journalWatermarkName, "journal/" + namespaceCheckpointName, "journal/" + namespaceCompactCheckpointName, "journal/" + nsGenName, "journal/" + metadataArchiveName:
			continue
		}
		if strings.HasPrefix(f.rel, "journal/"+journalHistoryDir+"/") {
			continue
		}
		b, e := os.ReadFile(filepath.Join(src, f.rel))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dst, f.rel), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	runs := 0
	for _, m := range st.desc.Segs {
		if m.Run {
			runs++
		}
	}
	t.Logf("generation=%d seq=%d sealed=%d tail=%d descriptors=%d segments=%d folded_runs=%d metadata_full_bytes=%d metadata_incremental_bytes=%d reused_objects=%d", st.desc.Generation, seq, im.tailAt, im.logical-im.tailAt, len(d), len(st.desc.Segs), runs, all, newBytes, reused)
	return im, all, newBytes, runs
}
func b354Restore(t *testing.T, cas string, im b354Image) {
	t.Helper()
	for _, f := range im.files {
		b, e := os.ReadFile(filepath.Join(cas, hex.EncodeToString(f.sha[:])))
		if e != nil || int64(len(b)) != f.size || sha256.Sum256(b) != f.sha {
			t.Fatal("verified archive component", e)
		}
		dest := filepath.Join(im.dst, f.name)
		if e = os.MkdirAll(filepath.Dir(dest), 0700); e != nil {
			t.Fatal(e)
		}
		if f.name == "journal/visibility.log" {
			w, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				t.Fatal(e)
			}
			if e = w.Truncate(im.logical); e == nil && len(b) > 0 {
				_, e = w.WriteAt(b, im.tailAt)
			}
			if e != nil {
				t.Fatal(e)
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
		} else if e = os.WriteFile(dest, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	// Compare independently restored copies: checkpoint-free replay versus
	// immediate exact checkpoint reuse. Copy preparation is outside timer.
	cpDest := t.TempDir()
	if e := os.CopyFS(cpDest, os.DirFS(im.dst)); e != nil {
		t.Fatal(e)
	}
	cp, e := os.ReadFile(filepath.Join(cas, hex.EncodeToString(im.checkpoint.sha[:])))
	if e != nil || int64(len(cp)) != im.checkpoint.size || sha256.Sum256(cp) != im.checkpoint.sha {
		t.Fatal("exact checkpoint blob", e)
	}
	if e = os.WriteFile(filepath.Join(cpDest, im.checkpoint.name), cp, 0600); e != nil {
		t.Fatal(e)
	}
	keys := []string{}
	expected := map[string][]byte{}
	for _, r := range im.roots {
		keys = append(keys, r.key)
		expected[r.key] = r.body
	}
	for i, dest := range []string{im.dst, cpDest} {
		at := time.Now()
		s, e := OpenStore(dest)
		wall := time.Since(at)
		if e != nil {
			t.Fatal("native restored open", e)
		}
		_, seq := s.journalEnd()
		if seq != im.seq {
			t.Fatal("restored exactly same sequence", seq, im.seq)
		}
		if got := b354Inventory(t, s, keys, expected); !reflect.DeepEqual(got, im.roots) {
			t.Fatal("exact native histories and current roots")
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("native restored deep proof", e, v.Issues)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		t.Logf("restored_seq=%d optional_checkpoint=%v open_wall=%s", seq, i != 0, wall)
	}
}
func TestBacklogRunBackup354(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, fold := range []bool{false, true} {
		t.Run(fmt.Sprint(fold), func(t *testing.T) {
			if !fold {
				t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
			}
			src := t.TempDir()
			cas := t.TempDir()
			s, e := OpenStore(src)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			keys := []string{}
			expected := map[string][]byte{}
			for i := 0; i < 32; i++ {
				keys = append(keys, fmt.Sprintf("k/%02d", i))
			}
			var images []b354Image
			var total, incremental int64
			var runCount int
			for gen := 0; gen < 3; gen++ {
				for i := 0; i < 1024; i++ {
					key := keys[i%len(keys)]
					off := (gen*1024 + i) * 7919 % (len(raw) - 512)
					b := raw[off : off+512]
					if fold {
						old := expected[key]
						ent, e := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(len(old)), size: int64(len(b))}, bytes.NewReader(b))
						if e != nil || ent.size != int64(len(old)+len(b)) {
							t.Fatal(e)
						}
						expected[key] = append(old, b...)
					} else {
						if _, e = seal199Put(s, "b", key, b, "application/octet-stream", nil); e != nil {
							t.Fatal(e)
						}
						expected[key] = bytes.Clone(b)
					}
				}
				end, seq := s.journalEnd()
				s.sealSegments()
				if _, e = s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1, fold: fold}); e != nil {
					t.Fatal(e)
				}
				// Actual unsealed durable tail after descriptor, not omitted from backup.
				key := keys[0]
				b := raw[gen*1024 : gen*1024+333]
				if _, e = seal199Put(s, "b", key, b, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
				expected[key] = bytes.Clone(b)
				if e = s.nsPublishNow(0); e != nil {
					t.Fatal(e)
				}
				roots := b354Inventory(t, s, keys, expected)
				_, seq = s.journalEnd()
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				im, a, n, r := b354Capture(t, src, t.TempDir(), cas, roots, seq)
				images = append(images, im)
				total += a
				incremental += n
				runCount += r
				s, e = OpenStore(src)
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, im := range images {
				b354Restore(t, cas, im)
			}
			t.Logf("fold=%v snapshots=%d cumulative_metadata_full=%d cumulative_incremental=%d folded_runs_total=%d", fold, len(images), total, incremental, runCount)
		})
	}
}
