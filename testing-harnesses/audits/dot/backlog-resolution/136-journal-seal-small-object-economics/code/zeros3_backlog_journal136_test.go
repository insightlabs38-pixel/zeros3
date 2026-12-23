package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type j136Accounting struct {
	total, journal, log, segments, other int64
	logical                              int64
}

func j136Account(t *testing.T, dir string) j136Accounting {
	t.Helper()
	var a j136Accounting
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if !i.Mode().IsRegular() {
			return nil
		}
		v := i.Sys().(*syscall.Stat_t).Blocks * 512
		a.total += v
		rel, e := filepath.Rel(dir, p)
		if e != nil {
			return e
		}
		if strings.HasPrefix(rel, "journal/") {
			a.journal += v
			if rel == "journal/visibility.log" {
				a.log += v
				a.logical = i.Size()
			} else if strings.HasSuffix(rel, ".zjh") {
				a.segments += v
			} else {
				a.other += v
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return a
}

type j136Version struct{ data []byte }

func j136Read(t *testing.T, s *Store, id string, want [32]byte, expect []byte) {
	t.Helper()
	m, e := s.servedManifest(id, want)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(m, byteRange{0, int64(len(expect)) - 1}, false)
	defer r.close()
	var got []byte
	for {
		p, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		got = append(got, p...)
	}
	if !bytes.Equal(got, expect) {
		t.Fatal("native retained body mismatch")
	}
}
func TestBacklogJournal136(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_BASE"))
	if e != nil {
		t.Fatal(e)
	}
	if len(raw) < 8<<20 {
		t.Fatal("actual source")
	}
	for _, mode := range []string{"default-compact2", "legacy-compact-put", "grouped-j2"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
			t.Setenv("ZEROS3_JOURNAL_COMPACT", "")
			t.Setenv("ZEROS3_JOURNAL_SEAL", "")
			if mode == "legacy-compact-put" {
				t.Setenv("ZEROS3_JOURNAL_COMPACT", "put")
			}
			if mode == "grouped-j2" {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			expected := map[string][]j136Version{}
			deleted := map[string]bool{}
			put := func(k string, q []byte) {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(q), true, ingestOptions{size: int64(len(q)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/json", map[string]string{"source": "CLDR", "kind": "body"}, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				expected[k] = append(expected[k], j136Version{bytes.Clone(q)})
			}
			at, cpu := time.Now(), heat93CPU()
			for i := 0; i < 3000; i++ {
				size := 256 + int(raw[i])
				off := i * 1024
				put(fmt.Sprintf("a/p/%05d.json", i), raw[off:off+size])
			}
			for i := 0; i < 3000; i++ {
				k := fmt.Sprintf("a/p/%05d.json", i)
				if i%5 == 0 {
					off := 4<<20 + i*1024
					size := 256 + int(raw[off])
					put(k, raw[off:off+size])
				}
				if i%13 == 0 {
					if e = s.DeleteObject("b", k); e != nil {
						t.Fatal(e)
					}
					deleted[k] = true
				}
			}
			t.Logf("mutation CPU=%s wall=%s", heat93CPU()-cpu, time.Since(at))
			s.sealSegments()
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			before := j136Account(t, dir)
			// v1 logical journal SHA must be independently identical across seal.
			var logical []byte
			if s.journal.group == nil && s.journal.log != nil {
				logical = make([]byte, s.journal.writeOffset)
				if _, e = s.journal.log.ReadAt(logical, 0); e != nil && e != io.EOF {
					t.Fatal(e)
				}
			}
			at, cpu = time.Now(), heat93CPU()
			report, e := s.maintainJournalSeal(1)
			if e != nil {
				t.Fatal(e)
			}
			sealCPU, sealWall := heat93CPU()-cpu, time.Since(at)
			after := j136Account(t, dir)
			if len(logical) > 0 {
				q := make([]byte, len(logical))
				if _, e = s.journal.log.ReadAt(q, 0); e != nil && e != io.EOF {
					t.Fatal(e)
				}
				if !bytes.Equal(q, logical) {
					t.Fatal("logical journal seal changed bytes")
				}
			}
			t.Logf("before=%+v after=%+v sealed=%+v logicalSHA=%x sealCPU=%s sealWall=%s", before, after, report, sha256.Sum256(logical), sealCPU, sealWall)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			rows, versions := 0, 0
			h := sha256.New()
			for i := 0; i < 3000; i++ {
				k := fmt.Sprintf("a/p/%05d.json", i)
				old, cur, e := s.ListVersions("b", k)
				if e != nil {
					t.Fatal(e)
				}
				want := expected[k]
				n := len(want) - 1
				if deleted[k] {
					n++
					if cur != nil {
						t.Fatal("deleted object remains")
					}
				} else {
					if cur == nil {
						t.Fatal("current object absent")
					}
					j136Read(t, s, cur.manifestUUID, cur.manifestSHA256, want[len(want)-1].data)
					rows++
					id := sha256.Sum256(want[len(want)-1].data)
					h.Write(id[:])
				}
				if len(old) != n {
					t.Fatalf("archived count %s %d != %d", k, len(old), n)
				}
				for j, v := range old {
					j136Read(t, s, v.manifestUUID, v.manifestSHA256, want[j].data)
					versions++
					id := sha256.Sum256(want[j].data)
					h.Write(id[:])
				}
			}
			heat93Verify(t, s)
			t.Logf("reopen current=%d history=%d exact=%x", rows, versions, h.Sum(nil))
		})
	}
}
