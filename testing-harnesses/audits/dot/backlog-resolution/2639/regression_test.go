package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogSealedSegmentMerge2639(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	for _, count := range []int{32, 128} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			must(s.CreateBucket("fixture"))
			expected := map[string][]byte{}
			var snap snapshotDescriptorV1
			var snapExpected map[string][]byte
			for i := 0; i < count; i++ {
				for j := 0; j < 16; j++ {
					k := fmt.Sprintf("item-%03d", j+(i%8)*16)
					at := ((i*16 + j) * 131) % 1000000
					v := raw[at : at+4096]
					_, e := s.PutObject("fixture", k, v, "", nil)
					must(e)
					expected[k] = v
				}
				if i == count/2 {
					snap, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
					must(e)
					snapExpected = map[string][]byte{}
					for k, v := range expected {
						snapExpected[k] = v
					}
				}
				end, seq := s.journalEnd()
				r, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1})
				must(e)
				if r.NewSegments != 1 {
					t.Fatal("new segment", r)
				}
			}
			end, _ := s.journalEnd()
			storeID := s.formatSnapshot().StoreID
			original := make([]byte, end)
			_, e = s.journal.log.ReadAt(original, 0)
			must(e)
			must(s.Close())
			clone := filepath.Join(t.TempDir(), "clone")
			cmd := exec.Command("cp", "-a", root, clone)
			b, e := cmd.CombinedOutput()
			if e != nil {
				t.Fatal(e, string(b))
			}
			dir := filepath.Join(clone, "journal")
			history := filepath.Join(dir, journalHistoryDir)
			data, e := os.ReadFile(filepath.Join(dir, journalSealDesc))
			must(e)
			d, e := decodeSealDesc(data)
			must(e)
			if len(d.Segs) != count || d.folded() {
				t.Fatal("old segments", len(d.Segs))
			}
			oldAllocated, oldBytes := int64(0), int64(0)
			var idx []sealIndexEntry
			var body bytes.Buffer
			body.Write(make([]byte, sealSegHeaderSize))
			for _, m := range d.Segs {
				p := filepath.Join(history, m.name())
				oldAllocated += allocatedBytes(p)
				oldBytes += m.Size
				ref := &sealSegRef{meta: m, path: p}
				must(ref.verify(make([]byte, 32768)))
				origIdx, e := ref.index(d.Store)
				must(e)
				f, e := os.Open(p)
				must(e)
				for _, entry := range origIdx {
					at := int64(body.Len())
					n, e := io.CopyN(&body, io.NewSectionReader(f, entry.compOff, entry.compLen), entry.compLen)
					must(e)
					if n != entry.compLen {
						t.Fatal(n)
					}
					entry.compOff = at
					idx = append(idx, entry)
				}
				must(f.Close())
			}
			m := sealSegMeta{Start: d.Segs[0].Start, End: d.End, FirstSeq: d.Segs[0].FirstSeq, LastSeq: d.LastSeq}
			for _, e := range idx {
				body.Write(e.encode())
			}
			copy(body.Bytes(), sealSegHeader(d.Store, m, len(idx)))
			sum := sha256.Sum256(body.Bytes())
			body.Write(sum[:])
			m.Size = int64(body.Len())
			m.SHA = sha256.Sum256(body.Bytes())
			merged := filepath.Join(history, m.name())
			must(os.WriteFile(merged, body.Bytes(), 0644))
			ref := &sealSegRef{meta: m, path: merged}
			must(ref.verify(make([]byte, 32768)))
			_, e = ref.index(d.Store)
			must(e)
			measure := func(path string, rep int) {
				t.Helper()
				at := time.Now()
				l, e := openJournalLog(path, storeID)
				must(e)
				opened := time.Since(at)
				buf := make([]byte, end)
				at = time.Now()
				n, e := l.ReadAt(buf, 0)
				must(e)
				read := time.Since(at)
				must(l.Close())
				if int64(n) != end || !bytes.Equal(buf, original) {
					t.Fatal("logical difference")
				}
				t.Logf("arm=%s rep=%d open=%s full-read=%s logical=%d", filepath.Base(path), rep, opened, read, n)
			}
			measure(clone, -1) // staged orphan before descriptor publication
			d.Generation++
			prior := d.Segs
			d.Segs = []sealSegMeta{m}
			must(writeFileDurable(filepath.Join(clone, "tmp"), filepath.Join(dir, journalSealDesc), d.encode()))
			measure(clone, -2) // old named files deliberately still present
			for _, old := range prior {
				must(os.Remove(filepath.Join(history, old.name())))
			}
			must(syncDir(history))
			t.Logf("native segments=%d→1 blocks=%d logical=%d old bytes=%d new bytes=%d old allocation=%d new allocation=%d", count, len(idx), end, oldBytes, m.Size, oldAllocated, allocatedBytes(merged))
			for i := 0; i < 5; i++ {
				measure(root, i)
				measure(clone, i)
			}
			check := func(path string) {
				ss, e := OpenStore(path)
				must(e)
				defer ss.Close()
				for k, v := range expected {
					_, got, e := ss.GetObject("fixture", k)
					must(e)
					if !bytes.Equal(got, v) {
						t.Fatal("current", k)
					}
				}
				for k, v := range snapExpected {
					f, e := ss.SnapshotOpenFile(snap.SnapshotID, k)
					must(e)
					b := make([]byte, len(v))
					n, e := f.ReadAt(b, 0)
					must(e)
					if n != len(v) || !bytes.Equal(b, v) {
						t.Fatal("snap", k)
					}
				}
				v, e := ss.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			}
			check(root)
			check(clone)
		})
	}
}
