package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"sync"
	"testing"
)

func TestMA939GitCheckedReuse(t *testing.T) {
	cases := []struct {
		file string
		alg  repGTAlgo
	}{
		{"../../ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ofs.pack", repGTSHA256},
		{"../../ma820/source/testing-harnesses/z3/gitz3/testdata/git-ref.pack", repGTSHA1},
		{"../../lr-git-semantic/data/nginx-lvl1.pack", repGTSHA1},
		{"../../lr-git-semantic/data/jq-lvl9.pack", repGTSHA1},
	}
	type proof struct {
		digest, raw [32]byte
		entries     int
		inflate     int64
		err         error
	}
	run := func(raw []byte, alg repGTAlgo) proof {
		p, e := repGTParsePackAt(bytes.NewReader(raw), int64(len(raw)), alg, repGitLimits())
		if e != nil {
			return proof{err: e}
		}
		stats, e := p.Resolve()
		if e != nil {
			return proof{err: e}
		}
		h := sha256.New()
		h.Write(p.Trailer)
		var n [8]byte
		for i, x := range p.Entries {
			h.Write(x.ID)
			binary.LittleEndian.PutUint64(n[:], uint64(x.ZEnd))
			h.Write(n[:])
			if i%47 == 0 {
				if e := p.InflateTo(i, io.Discard); e != nil {
					return proof{err: e}
				}
			}
		}
		return proof{digest: [32]byte(h.Sum(nil)), raw: sha256.Sum256(raw), entries: len(p.Entries), inflate: stats.Inflated}
	}
	var seq []proof
	var raw [][]byte
	for _, x := range cases {
		b, e := os.ReadFile(x.file)
		mustOK(t, e)
		raw = append(raw, b)
		p := run(b, x.alg)
		mustOK(t, p.err)
		seq = append(seq, p)
		t.Logf("fixed=%s entries=%d raw=%x logical=%x inflated=%d", x.file, p.entries, p.raw, p.digest, p.inflate)
	}
	var wg sync.WaitGroup
	for i, x := range cases {
		wg.Go(func() {
			for k := 0; k < 2; k++ {
				p := run(raw[i], x.alg)
				if p != seq[i] {
					t.Errorf("parallel Git integrity mismatch input=%s err=%v", x.file, p.err)
				}
			}
		})
	}
	wg.Wait()
}
