//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func lr678HistorySpace(t *testing.T, dir string) (int64, int64, int) {
	t.Helper()
	p := filepath.Join(dir, "journal", journalHistoryDir)
	files, e := os.ReadDir(p)
	if e != nil {
		t.Fatal(e)
	}
	var logical, physical int64
	d := filepath.Join(dir, "journal", journalSealDesc)
	fi, e := os.Stat(d)
	if e != nil {
		t.Fatal(e)
	}
	logical, physical = fi.Size(), allocatedBytes(d)
	for _, x := range files {
		info, e := x.Info()
		if e != nil || !info.Mode().IsRegular() {
			t.Fatal("history file type", e)
		}
		logical += info.Size()
		physical += allocatedBytes(filepath.Join(p, x.Name()))
	}
	return logical, physical, len(files)
}

// lr678Merge builds an ordinary single-segment image from verified block
// bytes in an offline scratch store, never replacing a live descriptor.
func lr678Merge(t *testing.T, dir, store string) {
	t.Helper()
	j := filepath.Join(dir, "journal")
	old, e := loadSealState(j, store)
	if e != nil || old == nil || len(old.segs) < 2 {
		t.Fatal("verified scratch inputs", e)
	}
	first, last := old.desc.Segs[0], old.desc.Segs[len(old.desc.Segs)-1]
	m := sealSegMeta{Start: first.Start, End: last.End, FirstSeq: first.FirstSeq, LastSeq: last.LastSeq}
	out := make([]byte, sealSegHeaderSize)
	var entries []sealIndexEntry
	for _, seg := range old.segs {
		f, e := os.Open(seg.path)
		if e != nil {
			t.Fatal(e)
		}
		for _, b := range seg.idx {
			offset := len(out)
			out = append(out, make([]byte, b.compLen)...)
			if _, e := f.ReadAt(out[offset:], b.compOff); e != nil {
				f.Close()
				t.Fatal(e)
			}
			b.compOff = int64(offset)
			entries = append(entries, b)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	copy(out, sealSegHeader(old.desc.Store, m, len(entries)))
	for _, b := range entries {
		out = append(out, b.encode()...)
	}
	inside := sha256.Sum256(out)
	out = append(out, inside[:]...)
	m.Size = int64(len(out))
	m.SHA = sha256.Sum256(out)
	got, e := parseSealSegment(old.desc.Store, m, out[:sealSegHeaderSize], out[len(out)-32-len(entries)*sealIndexEntrySize:len(out)-32])
	if e != nil || !slices.Equal(got, entries) {
		t.Fatal("new file retained exact block index", e)
	}
	p := filepath.Join(j, journalHistoryDir, m.name())
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(out); e != nil {
		f.Close()
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		f.Close()
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	d := *old.desc
	d.Generation++
	d.Segs = []sealSegMeta{m}
	if e = writeFileDurable(filepath.Join(dir, "tmp"), filepath.Join(j, journalSealDesc), d.encode()); e != nil {
		t.Fatal(e)
	}
	check, e := loadSealState(j, store)
	if e != nil || check == nil || len(check.segs) != 1 {
		t.Fatal("candidate file verified by stock reader", e)
	}
	// Remove only this offline clone's old pages after the stock verifier
	// accepted the replacement. The untouched baseline is still retained.
	for _, s := range old.segs {
		if e = os.Remove(s.path); e != nil {
			t.Fatal(e)
		}
	}
	if e = syncDir(filepath.Join(j, journalHistoryDir)); e != nil {
		t.Fatal(e)
	}
}

func TestLR678CoalescedSealedHistory(t *testing.T) {
	splitJournalWriter(t)
	for _, c := range []struct {
		name  string
		waves int
		wide  bool
	}{{"manual-short", 32, false}, {"ordinary-floor", 4, true}} {
		t.Run(c.name, func(t *testing.T) {
			l := newAuthLab(t)
			var anchors []journalCursor
			var lastKey string
			var seed [16]byte
			payload := bytes.Repeat([]byte("native exact archived bytes\n"), 201)
			for w := range c.waves {
				from, _ := l.s.journalEnd()
				for i := 0; ; i++ {
					key := fmt.Sprintf("q%02d-%06d", w, i)
					if c.wide {
						binary.LittleEndian.PutUint64(seed[:8], uint64(i+10000*w))
						var part []byte
						for x := range 15 {
							binary.LittleEndian.PutUint64(seed[8:], uint64(x))
							v := sha256.Sum256(seed[:])
							part = append(part, v[:]...)
						}
						key += "-" + hex.EncodeToString(part)
					}
					l.put(key, payload)
					lastKey = key
					end, _ := l.s.journalEnd()
					if !c.wide && i >= 31 || c.wide && end-from >= sealMinBytes+64<<10 {
						break
					}
					if i > 2500 {
						t.Fatal("ordinary floor fixture exceeded bound")
					}
				}
				if e := l.s.nsConsolidate(true); e != nil {
					t.Fatal(e)
				}
				minimum := int64(1)
				if c.wide {
					minimum = sealMinBytes
				}
				rep, e := l.s.maintainJournalSeal(minimum)
				if e != nil || rep.NewSegments != 1 {
					t.Fatal("expected one real segment per wave", rep, e)
				}
				if w == c.waves/4 || w == c.waves/2 || w == c.waves-2 {
					cur, e := readJournalCursorJ1(l.s, nil)
					if e != nil {
						t.Fatal(e)
					}
					anchors = append(anchors, cur)
				}
			}
			id := l.s.formatSnapshot().StoreID
			l.close()
			clone := t.TempDir()
			if e := os.CopyFS(clone, os.DirFS(l.dir)); e != nil {
				t.Fatal(e)
			}
			lr678Merge(t, clone, id)
			oldBytes, oldPhys, oldN := lr678HistorySpace(t, l.dir)
			newBytes, newPhys, newN := lr678HistorySpace(t, clone)
			t.Logf("LR678 space case=%s segments_before=%d segments_after=%d bytes_before=%d bytes_after=%d physical_before=%d physical_after=%d", c.name, oldN, newN, oldBytes, newBytes, oldPhys, newPhys)
			var seq []byte
			var opened [2]*Store
			for i, dir := range []string{l.dir, clone} {
				s, e := OpenStoreShared(dir)
				if e != nil {
					t.Fatal(e)
				}
				opened[i] = s
				defer s.Close()
				end, _ := s.journalEnd()
				content := make([]byte, end)
				if _, e := s.journal.log.ReadAt(content, 0); e != nil {
					t.Fatal(e)
				}
				if i == 0 {
					seq = content
				} else if !bytes.Equal(seq, content) {
					t.Fatal("logical journal changed")
				}
				result, e := s.Verify(true)
				if e != nil || !result.OK() {
					t.Fatal("stock full deep verification", result, e)
				}
				service, sig := newTestServerAndSignerFor(t, s)
				server := httptest.NewServer(service)
				defer server.Close()
				resp := doSignedRequest(t, server.Client(), server.URL, sig, http.MethodGet, "/b/"+lastKey, nil, map[string]string{"Range": "bytes=17-4112"})
				b, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				if e != nil || resp.StatusCode != http.StatusPartialContent || !bytes.Equal(b, payload[17:4113]) {
					t.Fatal("signed survivor", e)
				}
			}
			for _, older := range anchors {
				tail, e := readJournalCursorJ1(opened[0], &older)
				if e != nil {
					t.Fatal(e)
				}
				for trial := 0; trial < 7; trial++ {
					for arm := 0; arm < 2; arm++ {
						mode := (trial + arm) % 2
						s := opened[mode]
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						now := time.Now()
						for range 7 {
							v, e := readJournalCursorJ1(s, &older)
							if e != nil || v != tail {
								t.Fatal("older cursor no longer verified", e)
							}
						}
						ns := time.Since(now).Nanoseconds()
						runtime.ReadMemStats(&b)
						t.Logf("LR678 cursor case=%s anchor=%d mode=%d trial=%d checks=7 alloc=%d wall=%d", c.name, older.Offset, mode, trial, b.TotalAlloc-a.TotalAlloc, ns)
					}
				}
			}
		})
	}
}
