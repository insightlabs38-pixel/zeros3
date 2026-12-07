from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func repPQdecodeRangeMode(');b=s.index('// repPQreplayTokens',a)
m=s[a:b]
old='''		b, err := d.seg(si)
		if err != nil {
			return d.stats, err
		}'''
new='''		if n <= 8<<10 && (s.Kind == repPQSegData || s.Kind == repPQSegDict) &&
			s.Comp == repPQCompNone && (a != 0 || z != s.Total) {
			// Rebuild and check the entire logical page before emitting
			// one owned slice of its exact physical overlap.
			j, err := d.pagePrep(si)
			if err != nil {
				return d.stats, err
			}
			if d.cp == nil {
				d.cp = repPQNewCompressor(repPQCodecNone, d.lim)
			}
			b, err := repPQrawPartialPage(j, si, a, z)
			if err != nil {
				return d.stats, err
			}
			if _, err := w.Write(b); err != nil {
				return d.stats, err
			}
			continue
		}
		b, err := d.seg(si)
		if err != nil {
			return d.stats, err
		}'''
assert m.count(old)==1
m=m.replace(old,new)
m+='''func repPQrawPartialPage(j *repPQpageJob, si int, a, z int64) ([]byte, error) {
	s := j.s
	n := len(j.levels) + len(j.values)
	if int64(n) != int64(s.Page.Comp) {
		return nil, repPQrecipeErr("page payload is %d bytes, its header says %d", n, s.Page.Comp)
	}
	total := int64(len(s.Hdr) + n)
	if total != s.Total {
		return nil, repPQrecipeErr("segment %d rebuilt as %d bytes, expected %d", si, total, s.Total)
	}
	out := make([]byte, z-a)
	var at int64
	w := 0
	for _, part := range [3][]byte{s.Hdr, j.levels, j.values} {
		end := at + int64(len(part))
		lo, hi := max(a, at)-at, min(z, end)-at
		if lo < hi {
			w += copy(out[w:], part[lo:hi])
		}
		at = end
	}
	return out, nil
}

'''
s=s[:a]+m+s[b:]
p.write_text(s)
