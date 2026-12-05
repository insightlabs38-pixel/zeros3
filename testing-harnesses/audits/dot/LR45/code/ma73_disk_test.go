package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A real ReaderAt and the production window defaults above its 32 MiB cutoff.
// The repeated base is intentional: verify operation ordering with many ties.
func TestMA73FileAboveAuthorityCutoff(t *testing.T) {
	if os.Getenv("MA73_LARGE") != "1" {
		t.Skip("opt in to disk lane")
	}
	const size = 34*(1<<20) + 4139
	root := t.TempDir()
	basePath, targetPath, recordPath := filepath.Join(root, "base"), filepath.Join(root, "target"), filepath.Join(root, "record")
	base, e := os.Create(basePath)
	m73OK(t, e)
	defer base.Close()
	target, e := os.Create(targetPath)
	m73OK(t, e)
	defer target.Close()
	record, e := os.Create(recordPath)
	m73OK(t, e)
	defer record.Close()
	bd, td := sha256.New(), sha256.New()
	for off := 0; off < size; off += 1 << 20 {
		n := min(1<<20, size-off)
		p := m73Data(n, uint64(off/(1<<20)%5+445), true)
		_, e = base.Write(p)
		m73OK(t, e)
		bd.Write(p)
		for j := 11; j < n; j += 91739 {
			p[j] ^= 253
		}
		_, e = target.Write(p)
		m73OK(t, e)
		td.Write(p)
	}
	var known [32]byte
	bd.Sum(known[:0])
	src := &m73Meter{ReaderAt: base}
	w := authWParams(1, size)
	w.Coded, w.Resid, w.Demote = true, true, true
	x, e := dwDcoreBuildWIndex(src, size, w.Anchor, w.Workers, &known)
	m73OK(t, e)
	buildB, buildCalls := src.n.Load(), src.c.Load()
	st, e := dwDcoreWEncode(record, target, size, src, size, x, w)
	m73OK(t, e)
	stat, e := record.Stat()
	m73OK(t, e)
	if st.RecordBytes != stat.Size() || st.Frames != 35 || st.CopyBytes+st.LiteralBytes != size {
		t.Fatalf("unexpected native stats: %+v", st)
	}
	wr, e := dwDcoreOpenWRecord(record, stat.Size())
	m73OK(t, e)
	whole := sha256.New()
	ds, e := wr.Decode(whole, base, w)
	m73OK(t, e)
	if !bytes.Equal(whole.Sum(nil), td.Sum(nil)) {
		t.Fatal("whole object hash")
	}
	out := make([]byte, 197)
	_, e = target.ReadAt(out, size-int64(len(out)))
	m73OK(t, e)
	end, rs, e := wr.DecodeRange(base, w, size-int64(len(out)), int64(len(out)))
	m73OK(t, e)
	if !bytes.Equal(out, end) || rs.Frames != 1 {
		t.Fatal("wrong tail")
	}
	file, e := os.ReadFile(recordPath)
	m73OK(t, e)
	sha := sha256.Sum256(file)
	fmt.Printf("ma73-disk result=%s size=%d record=%d frames=%d indexB=%d indexCalls=%d encodeB=%d decodeB=%d tailB=%d\n", hex.EncodeToString(sha[:]), size, len(file), st.Frames, buildB, buildCalls, src.n.Load()-buildB, ds.BaseReadBytes, rs.BaseReadBytes)
}
