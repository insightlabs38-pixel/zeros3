#!/usr/bin/env python3
"""Run one proven-isolated hard replay with the same global token."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func repPQdecodeRangeMode(')
b=s.index('// repPQreplayTokens',a)
m=s[a:b]
old='''		if workers > 1 && (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard {
			if err := drain(workers - 1); err != nil {'''
new='''		if workers > 1 && (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard {
			if n <= 1<<10 && len(q) == 0 && repPQaloneBeforeBarrier(rec.Segs[si+1:], end) {
				// No other hard page can overlap this one. Keep exactly
				// the existing global replay budget without cloning.
				if err := d.writeIsolatedHardPage(w, si, a, z); err != nil {
					return d.stats, err
				}
				continue
			}
			if err := drain(workers - 1); err != nil {'''
assert m.count(old)==1
m=m.replace(old,new)
m+='''// repPQaloneBeforeBarrier follows the existing drain order: zero-size
// segments are skipped, and nonhard segments drain before their own replay.
func repPQaloneBeforeBarrier(rest []repPQSeg, end int64) bool {
	for i := range rest {
		next := &rest[i]
		if next.Off >= end {
			return true
		}
		if next.Total != 0 {
			return (next.Kind != repPQSegData && next.Kind != repPQSegDict) || next.Comp < repPQcompHard
		}
	}
	return true
}

func repPQfinishWithToken(cp *repPQCompressor, j *repPQpageJob) ([]byte, error) {
	repPQreplayTokens <- struct{}{}
	defer func() { <-repPQreplayTokens }()
	return repPQpageFinish(cp, j)
}

func (d *repPQdecoder) writeIsolatedHardPage(w io.Writer, si int, a, z int64) error {
	j, err := d.pagePrep(si)
	if err != nil {
		return err
	}
	b, err := repPQfinishWithToken(repPQNewCompressor(repPQCodecNone, d.lim), j)
	if err != nil {
		return err
	}
	if total := d.rec.Segs[si].Total; int64(len(b)) != total {
		return repPQrecipeErr("segment rebuilt as %d bytes, expected %d", len(b), total)
	}
	_, err = w.Write(b[a:z])
	return err
}

'''
s=s[:a]+m+s[b:];p.write_text(s)
