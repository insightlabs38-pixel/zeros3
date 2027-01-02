package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func growth5600(old, size int) int {
	if old == 0 {
		return size
	}
	return min(maxJournalGroup, max(size, old+old/2))
}

type scanResult5600 struct {
	s             journalScan
	p             journalGroupPos
	hash          [32]byte
	count         int
	applyErr, err string
}
type pypi5600 struct {
	Filename, ID, SHA256, Project string
	V                             int64
}

func read5600(t *testing.T) [][]byte {
	f, e := os.Open(os.Getenv("ZS_PYPI5600"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	s := bufio.NewScanner(z)
	var out [][]byte
	for s.Scan() {
		var p pypi5600
		if e = json.Unmarshal(s.Bytes(), &p); e != nil {
			t.Fatal(e)
		}
		if len(p.ID) < 32 || len(p.SHA256) != 64 || p.Filename == "" {
			t.Fatal("real input")
		}
		raw, e := json.Marshal(journalPutPayload{Bucket: "pypi", Key: p.Project + "/" + p.Filename, ManifestUUID: p.ID[:8] + "-" + p.ID[8:12] + "-" + p.ID[12:16] + "-" + p.ID[16:20] + "-" + p.ID[20:32], ManifestSHA256: p.SHA256, Size: p.V, ETag: p.SHA256[:32], ContentType: "application/octet-stream", VersionID: "null"})
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, raw)
	}
	if s.Err() != nil || len(out) != 21559 {
		t.Fatal(s.Err(), len(out))
	}
	return out
}
func groupTrace5600(t *testing.T, payloads [][]byte, kind int) ([]byte, int, int) {
	data := bytes.NewBuffer(journalGroupFileHeader("12345678-1234-1234-1234-123456789abc"))
	_, pos, e := journalGroupHeader(bytes.NewReader(data.Bytes()))
	if e != nil {
		t.Fatal(e)
	}
	sizes := 0
	largest := 0
	for i, group := 0, 0; i < len(payloads); group++ {
		n := 64
		switch kind {
		case 0:
			n = group + 1
		case 1:
			n = 1 + (group*31)%192
		case 2:
			n = 4096
		case 3:
			if group == 8 {
				n = 4096
			} else {
				n = 64
			}
		}
		n = min(n, len(payloads)-i)
		b := make([]byte, journalGroupBegin)
		for j := 0; j < n; j++ {
			p := payloads[i+j]
			start := len(b)
			var h [journalHeaderSize]byte
			copy(h[:4], journalMagic)
			binary.BigEndian.PutUint16(h[4:6], journalFrameVersion)
			h[6] = recordTypePutObjectRoot
			binary.BigEndian.PutUint64(h[8:16], pos.sequence+uint64(j)+1)
			binary.BigEndian.PutUint32(h[16:20], uint32(len(p)))
			b = append(b, h[:]...)
			b = append(b, p...)
			b = binary.BigEndian.AppendUint32(b, crc32.Checksum(b[start:], castagnoliTable))
		}
		b, pos = journalSealGroup(b, pos, n)
		if len(b) > maxJournalGroup {
			t.Fatal("native bound")
		}
		data.Write(b)
		sizes++
		largest = max(largest, len(b))
		i += n
	}
	return data.Bytes(), sizes, largest
}
func do5600(t *testing.T, body []byte, mode int, keep bool) (scanResult5600, uint64, int64) {
	h := sha256.New()
	c := 0
	var saved []journalRecord
	fn := func(r journalRecord) error {
		c++
		var b [9]byte
		binary.LittleEndian.PutUint64(b[:], r.seq)
		b[8] = r.recType
		h.Write(b[:])
		h.Write(r.payload)
		if keep {
			saved = append(saved, r)
		}
		return nil
	}
	f := stock5600
	if mode == 1 {
		f = scanJournalGroups
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	s, p, ae, e := f(bytes.NewReader(body), 0, int64(len(body)), 0, keep, fn)
	elapsed := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&after)
	var hash [32]byte
	copy(hash[:], h.Sum(nil))
	if keep {
		h.Reset()
		for _, r := range saved {
			var b [9]byte
			binary.LittleEndian.PutUint64(b[:], r.seq)
			b[8] = r.recType
			h.Write(b[:])
			h.Write(r.payload)
		}
		if !bytes.Equal(hash[:], h.Sum(nil)) {
			t.Fatal("kept record lifetime")
		}
	}
	str := func(e error) string {
		if e == nil {
			return ""
		}
		return e.Error()
	}
	return scanResult5600{s, p, hash, c, str(ae), str(e)}, after.TotalAlloc - before.TotalAlloc, elapsed
}
func TestJournalGrowth5600(t *testing.T) {
	payloads := read5600(t)
	for kind := 0; kind < 4; kind++ {
		stream, n, largest := groupTrace5600(t, payloads, kind)
		var base scanResult5600
		for rep := 0; rep < 2; rep++ {
			for j := 0; j < 2; j++ {
				mode := (j + rep) % 2
				r, alloc, ns := do5600(t, stream, mode, false)
				if r.count != len(payloads) || r.err != "" || r.applyErr != "" || r.s.Damage != nil || r.s.ValidEnd != int64(len(stream)) {
					t.Fatal("valid scan", r)
				}
				if rep == 0 && j == 0 {
					base = r
				} else if !reflect.DeepEqual(base, r) {
					t.Fatal("result mismatch")
				}
				t.Logf("profile%d rep%d mode%d groups%d bytes%d largest%d frames%d alloc%d ns%d exact", kind, rep, mode, n, len(stream), largest, r.count, alloc, ns)
			}
		}
		// The original callback contract retains private copies only with keep=true.
		a, _, _ := do5600(t, stream, 0, true)
		b, _, _ := do5600(t, stream, 1, true)
		if !reflect.DeepEqual(a, b) || a.hash != base.hash {
			t.Fatal("retained scan")
		}
	}
	for _, p := range [][2]int{{0, 1}, {100, 101}, {100, 100000}, {maxJournalGroup - 1, maxJournalGroup}, {1 << 24, 1<<24 + 1}} {
		n := growth5600(p[0], p[1])
		if n < p[1] || n > maxJournalGroup {
			t.Fatal(p, n)
		}
	}
}

func TestNativeJournalOpen5600(t *testing.T) {
	p := read5600(t)
	stream, _, _ := groupTrace5600(t, p, 0)
	path := filepath.Join(t.TempDir(), "visibility.log")
	if err := os.WriteFile(path, stream, 0600); err != nil {
		t.Fatal(err)
	}
	for _, readOnly := range []bool{true, false} {
		f, e := os.OpenFile(path, os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		n := 0
		j, ae, e := openGroupedJournal(f, path, journalOpenOpts{grouped: true, readOnly: readOnly, storeID: "12345678-1234-1234-1234-123456789abc", apply: func(r journalRecord) error {
			if r.seq != uint64(n+1) || r.recType != recordTypePutObjectRoot || !bytes.Equal(r.payload, p[n]) {
				t.Fatal("native reopen payload", n)
			}
			n++
			return nil
		}})
		if ae != nil || e != nil || j == nil || n != len(p) || j.writeOffset != int64(len(stream)) || j.nextSeq != uint64(n+1) {
			t.Fatal("native reopen", n, ae, e)
		}
		if e = j.f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	// The apply error must not truncate subsequent valid scan progress.
	sentinel := errors.New("deliberate application stop")
	for _, fn := range []func(io.ReaderAt, int64, int64, uint64, bool, func(journalRecord) error) (journalScan, journalGroupPos, error, error){stock5600, scanJournalGroups} {
		n := 0
		sc, pos, ae, e := fn(bytes.NewReader(stream), 0, int64(len(stream)), 0, false, func(r journalRecord) error {
			n++
			if n == 17 {
				return sentinel
			}
			return nil
		})
		if n != 17 || !errors.Is(ae, sentinel) || e != nil || sc.ValidEnd != int64(len(stream)) || pos.sequence != uint64(len(p)) || sc.Damage != nil {
			t.Fatal("callback semantics", n, ae, e)
		}
	}
}
