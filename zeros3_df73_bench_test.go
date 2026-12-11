package main

import (
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

// DF73 journal byte/work budget: one logical operation stream per workload,
// written by each journal writer mode, then accounted by record type.
//
//	ZEROS3_DF73_BUDGET=1 go test -run TestDF73Budget -v .
type df73Mode struct {
	name   string
	env    map[string]string
	binary bool // J2 research.binary (compact PUT in groups)
}

var df73Modes = []df73Mode{
	{name: "j1-compact2"},
	{name: "j1-compact", env: map[string]string{"ZEROS3_JOURNAL_COMPACT": "put"}},
	{name: "j1-json", env: map[string]string{"ZEROS3_JOURNAL_COMPACT": "off"}},
	{name: "j2-json", env: map[string]string{"ZEROS3_JOURNAL_FORMAT": "j2"}},
	{name: "j2-binary", env: map[string]string{"ZEROS3_JOURNAL_FORMAT": "j2"}, binary: true},
}

type df73Op struct {
	kind        byte // 'p' put, 'd' delete, 'x' prune all history of bucket
	bucket, key string
	size        int
	ctype       string
}

func df73Workload(name string, n int) []df73Op {
	var ops []df73Op
	key := func(i int) string { return fmt.Sprintf("dir%03d/key-%08d", i%97, i) }
	long := func(i int) string {
		return fmt.Sprintf("tenant-%02d/project/%s/build/artifacts/%08d/output-shard.bin", i%7, strings.Repeat("segment-", 16), i)
	}
	switch name {
	case "put-tiny":
		for i := range n {
			ops = append(ops, df73Op{'p', "b", key(i), 64, "text/plain"})
		}
	case "overwrite":
		for v := range 4 {
			for i := range n / 4 {
				_ = v
				ops = append(ops, df73Op{'p', "b", key(i), 256, "application/octet-stream"})
			}
		}
	case "delete":
		for i := range n / 2 {
			ops = append(ops, df73Op{'p', "b", key(i), 256, "text/plain"})
		}
		for i := range n / 2 {
			ops = append(ops, df73Op{'d', "b", key(i), 0, ""})
		}
	case "prune":
		for v := range 3 {
			for i := range n / 4 {
				_ = v
				ops = append(ops, df73Op{'p', "b", key(i), 256, "text/plain"})
			}
		}
		ops = append(ops, df73Op{kind: 'x', bucket: "b"})
	case "mixed":
		buckets := []string{"logs", "media-assets-production", "b"}
		types := []string{"text/plain", "application/json", "image/png", "application/x-custom-thing"}
		for i := range n {
			b := buckets[i%3]
			k := key(i % (n / 3))
			if i%5 == 0 {
				k = long(i % (n / 5))
			}
			if i%7 == 6 {
				ops = append(ops, df73Op{'d', b, k, 0, ""})
				continue
			}
			ops = append(ops, df73Op{'p', b, k, 64 + i%2048, types[i%4]})
		}
	}
	return ops
}

type df73Budget struct {
	journal, store, alloc int64
	sealed                int64 // history segment bytes after sealing the whole journal (v1 only)
	frames, syncs, ops    int
	byType                map[byte][2]int64 // frames, bytes (header+payload+crc)
	elapsed               time.Duration
}

func df73AllocBytes(dir string) (n int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if fi, e := d.Info(); e == nil {
			if st, ok := fi.Sys().(*syscall.Stat_t); ok {
				n += st.Blocks * 512
			}
		}
		return nil
	})
	return n
}

func df73Run(t *testing.T, dir string, m df73Mode, ops []df73Op) df73Budget {
	for k, v := range m.env {
		t.Setenv(k, v)
	}
	var b df73Budget
	withTestHook(t, func(p string) {
		if p == hookAfterJournalSync {
			b.syncs++
		}
	})
	var s *Store
	var err error
	if m.binary {
		s, err = openStoreWithFeatures(dir, true, true, false, false, false, storeResearch{binary: true})
	} else {
		s, err = OpenStore(dir)
	}
	mustOK(t, err)
	buckets := map[string]bool{}
	body := make([]byte, 4096)
	b.syncs = 0
	start := time.Now()
	for i, op := range ops {
		if !buckets[op.bucket] {
			mustOK(t, s.CreateBucket(op.bucket))
			buckets[op.bucket] = true
		}
		switch op.kind {
		case 'p':
			copy(body, fmt.Sprintf("v%d-%s", i, op.key))
			_, err := s.PutObject(op.bucket, op.key, body[:op.size], op.ctype, nil)
			mustOK(t, err)
		case 'd':
			_ = s.DeleteObject(op.bucket, op.key)
		case 'x':
			keep := 0
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: op.bucket, Prefix: "", KeepLast: &keep})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		}
	}
	b.elapsed = time.Since(start)
	b.ops = len(ops)
	mustOK(t, s.Close())
	b.store, b.alloc = dirBytes(t, dir), df73AllocBytes(dir)
	jf := filepath.Join(dir, "journal", "visibility.log")
	fi, err := os.Stat(jf)
	mustOK(t, err)
	b.journal = fi.Size()
	f, err := os.Open(jf)
	mustOK(t, err)
	defer f.Close()
	b.byType = map[byte][2]int64{}
	apply := func(r journalRecord) error {
		v := b.byType[r.recType]
		v[0]++
		v[1] += int64(journalHeaderSize + len(r.payload) + 4)
		b.byType[r.recType] = v
		b.frames++
		return nil
	}
	if journalIsGrouped(f) {
		_, _, aerr, err := scanJournalGroups(f, 0, fi.Size(), 0, false, apply)
		mustOK(t, err)
		mustOK(t, aerr)
	} else {
		_, aerr, err := scanJournalRange(f, 0, fi.Size(), 0, false, apply)
		mustOK(t, err)
		mustOK(t, aerr)
	}
	if !journalIsGrouped(f) {
		s, err := OpenStore(dir)
		mustOK(t, err)
		_, err = s.maintainJournalSeal(1)
		mustOK(t, err)
		mustOK(t, s.Close())
		segs, _ := filepath.Glob(filepath.Join(dir, "journal", journalHistoryDir, "*"))
		for _, g := range segs {
			if fi, err := os.Stat(g); err == nil {
				b.sealed += fi.Size()
			}
		}
	}
	return b
}

func TestDF73Budget(t *testing.T) {
	if os.Getenv("ZEROS3_DF73_BUDGET") == "" {
		t.Skip("set ZEROS3_DF73_BUDGET=1")
	}
	n := 2000
	for _, w := range []string{"put-tiny", "overwrite", "delete", "prune", "mixed"} {
		ops := df73Workload(w, n)
		for _, m := range df73Modes {
			t.Run(w+"/"+m.name, func(t *testing.T) {
				dir := t.TempDir()
				b := df73Run(t, dir, m, ops)
				var types []int
				for k := range b.byType {
					types = append(types, int(k))
				}
				sort.Ints(types)
				var parts []string
				frameBytes := int64(0)
				for _, k := range types {
					v := b.byType[byte(k)]
					frameBytes += v[1]
					parts = append(parts, fmt.Sprintf("t%d:%dx%.0fB", k, v[0], float64(v[1])/float64(v[0])))
				}
				t.Logf("%-9s %-10s ops=%d frames=%d syncs=%d journal=%d B (%.1f B/op, wrapper %d B, sealed %d B) store=%d alloc=%d %.2fms/op  %s",
					w, m.name, b.ops, b.frames, b.syncs, b.journal, float64(b.journal)/float64(b.ops), b.journal-frameBytes, b.sealed,
					b.store, b.alloc, float64(b.elapsed.Microseconds())/1000/float64(b.ops), strings.Join(parts, " "))
			})
		}
	}
}

// TestDF73Step writes a few PUTs and DELETEs into the store at
// ZEROS3_DF73_STEP (creating bucket "b" if needed): a step of the
// older-build compatibility receipts.
func TestDF73Step(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF73_STEP")
	if dir == "" {
		t.Skip("set ZEROS3_DF73_STEP")
	}
	s, err := OpenStore(dir)
	mustOK(t, err)
	if s.HeadBucket("b") != nil {
		mustOK(t, s.CreateBucket("b"))
	}
	for i := range 20 {
		_, err := s.PutObject("b", fmt.Sprintf("step-%02d", i), []byte("x"), "", nil)
		mustOK(t, err)
	}
	for i := range 10 {
		mustOK(t, s.DeleteObject("b", fmt.Sprintf("step-%02d", i)))
	}
	f := s.formatSnapshot()
	t.Logf("features %v journal_compact %q", f.Features, f.JournalCompact)
	mustOK(t, s.Close())
}

// TestDF73Checkpoint publishes a namespace checkpoint for the store at
// ZEROS3_DF73_CKPT (a benchmark fixture step).
func TestDF73Checkpoint(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF73_CKPT")
	if dir == "" {
		t.Skip("set ZEROS3_DF73_CKPT")
	}
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
}

// BenchmarkDF73SealVerify times what every open spends verifying sealed
// history (descriptor, every segment's SHA-256, its index) for the store at
// ZEROS3_DF69_STORE.
func BenchmarkDF73SealVerify(b *testing.B) {
	dir := os.Getenv("ZEROS3_DF69_STORE")
	if dir == "" {
		b.Skip()
	}
	format, err := loadOrInitFormat(dir, dir+"/FORMAT.json")
	if err != nil {
		b.Fatal(err)
	}
	for range b.N {
		st, err := loadSealState(filepath.Join(dir, "journal"), format.StoreID)
		if err != nil || st == nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkDF73Cursor: a tail cursor, and one that validates the boundary
// just before the tail, for the store at ZEROS3_DF69_STORE (v1 or J2).
func BenchmarkDF73Cursor(b *testing.B) {
	dir := os.Getenv("ZEROS3_DF69_STORE")
	if dir == "" {
		b.Skip()
	}
	tail, err := readJournalCursor(dir, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("tail", func(b *testing.B) {
		for range b.N {
			if _, err := readJournalCursor(dir, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
	// The worst previous cursor: the boundary just before the tail (a cursor
	// equal to the tail returns at once), which both formats verify by a scan
	// from a verified start and a prefix proof.
	var prev journalCursor
	s, err := OpenStoreShared(dir)
	if err != nil {
		b.Fatal(err)
	}
	prev = tail
	if s.journal.group != nil {
		_, pos, _, err := scanJournalGroups(s.journal.f, 0, tail.Offset-1, 0, false, nil)
		if err != nil {
			b.Fatal(err)
		}
		prev.Offset, prev.Group, prev.Sequence, prev.Digest = pos.end, pos.number, pos.sequence, hex.EncodeToString(pos.digest[:])
	} else {
		sc, _, err := scanJournalRange(s.journal.log, 0, tail.Offset-1, 0, false, nil)
		if err != nil {
			b.Fatal(err)
		}
		blocks, err := journalBlockHashesN(s.journal.log, sc.ValidEnd, journalCursorBlock, nil, 0)
		if err != nil {
			b.Fatal(err)
		}
		prev.Offset, prev.Sequence, prev.Digest = sc.ValidEnd, sc.LastSeq, journalCursorDigest(sc.ValidEnd, journalCursorBlock, blocks)
	}
	s.Close()
	if _, err := readJournalCursor(dir, &prev); err != nil {
		b.Fatal(err)
	}
	b.Run("validate-previous", func(b *testing.B) {
		for range b.N {
			if _, err := readJournalCursor(dir, &prev); err != nil {
				b.Fatal(err)
			}
		}
	})
}
