package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type do425Row struct {
	raw, coded []byte
	sha        [32]byte
	codec      byte
	group      int
}

func TestBacklogDictOrder425(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	prior := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = prior }()
	var rows []do425Row
	var batch []compactCandidate
	known := map[[32]byte]bool{}
	for g, path := range []string{"base151/zeros3.go", "ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		for at := 0; at+64<<10 <= len(raw) && len(rows) < 32*(g+1); at += 64 << 10 {
			b := raw[at : at+64<<10]
			h := sha256.Sum256(b)
			if known[h] {
				continue
			}
			known[h] = true
			rows = append(rows, do425Row{raw: b, sha: h, group: g})
			batch = append(batch, compactCandidate{sum: h, size: int64(len(b))})
		}
		if len(rows) != 32*(g+1) {
			t.Fatal("actual group coverage", g, len(rows))
		}
	}
	dicts := make([]*packDict, 3)
	for i := range dicts {
		var recs [][]byte
		for _, r := range rows {
			if r.group == i {
				recs = append(recs, r.raw)
			}
		}
		d := newNativeDict(coverPackDict(recs, packDictMaxBytes), batch)
		if d == nil {
			t.Fatal("actual dictionary", i)
		}
		for _, old := range dicts[:i] {
			if old.sha == d.sha || old.copySHA == d.sha || old.sha == d.copySHA || old.copySHA == d.copySHA {
				t.Fatal("unexpected identical context")
			}
		}
		dicts[i] = d
		c := newPackCompressor()
		c.native = true
		c.blockLog = nativeBlockLog
		c.num = packNumeric
		c.blk = d
		n := 0
		for j := range rows {
			r := &rows[j]
			if r.group != i {
				continue
			}
			p, k := c.encode(r.raw)
			r.coded, r.codec = bytes.Clone(p), k
			if k == packCodecNative {
				n++
			}
		}
		t.Logf("actual dictionary=%d bytes=%d native_records=%d", i, len(d.stream), n)
	}
	// Same exact encoded payloads and two native context copies in both
	// independent packs; only physical data-record order changes.
	var baselineSize int64
	for _, cluster := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.newPackBuilder(tierCold, nil, len(rows)+2*len(dicts))
		if e != nil {
			t.Fatal(e)
		}
		for _, d := range dicts {
			p.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
		}
		order := slices.Clone(rows)
		slices.SortStableFunc(order, func(a, b do425Row) int {
			if cluster && a.group != b.group {
				return a.group - b.group
			}
			return bytes.Compare(a.sha[:], b.sha[:])
		})
		for _, r := range order {
			p.addEncoded(r.sha, len(r.raw), r.coded, r.codec)
		}
		for _, d := range dicts {
			p.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
		}
		path, _, e := p.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, entries, e := verifyPackFile(path)
		if e != nil {
			t.Fatal(e)
		}
		info, e = s.publishPack(tierCold, path, entries)
		if e != nil {
			t.Fatal(e)
		}
		if baselineSize == 0 {
			baselineSize = info.size
		} else if baselineSize != info.size {
			t.Fatal("same encoded size", baselineSize, info.size)
		}
		st := s.packSnap()
		for _, mode := range []string{"group", "mixed", "sequential"} {
			for rep := range 3 {
				var winReads, winBytes, fetchRecords int64
				at := time.Now()
				for q := range 24 {
					w := &packWindows{}
					tr := &packTrace{}
					for j := range 12 {
						var i int
						switch mode {
						case "group":
							i = (q%3)*32 + (q*7+j*13)%32
						case "mixed":
							i = (q*29 + j*17) % 96
						case "sequential":
							i = (q*12 + j) % 96
						}
						r := rows[i]
						loc, ok := st.lookup(r.sha)
						if !ok {
							t.Fatal("actual pack locator")
						}
						off := int64((q*7919 + j*991) % (len(r.raw) - 4096))
						b, base, e := st.readPackedSpan(r.sha, loc, off, 4096, tr, w, nil)
						if e != nil || off < base || off+4096-base > int64(len(b)) || !bytes.Equal(b[off-base:off+4096-base], r.raw[off:off+4096]) {
							t.Fatal("native exact packed range", e)
						}
					}
					winReads += w.Reads
					winBytes += w.Bytes
					fetchRecords += tr.Chunks.Load()
				}
				t.Logf("cluster=%t mode=%s rep=%d pack_bytes=%d actual_ranges=288 win_reads=%d win_bytes=%d full_records=%d wall=%s", cluster, mode, rep, info.size, winReads, winBytes, fetchRecords, time.Since(at))
			}
		}
		s.Close()
	}
}
