"""MA3348 narrow version of the measured MA3344 read work reduction."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (d *authDeltaBody) prefetchFrames(')
j=s.index('\n// dict rebuilds',i)
v=s[i:j]
q="""	var jobs []job
	for k := sort.SearchInts(d.pf, lo); k < len(d.pf) && d.pf[k] <= hi && len(jobs) < 8; k++ {
		i := d.pf[k]
		f := d.hdr.frames[i]
"""
assert v.count(q)==1
v=v.replace(q,"""	first := sort.SearchInts(d.pf, lo)
	if first+1 >= len(d.pf) || d.pf[first+1] > hi {
		return // fewer than two advertised candidates, even without cache hits
	}
	var ids [8]int
	n := 0
	for k := first; k < len(d.pf) && d.pf[k] <= hi && n < len(ids); k++ {
		i := d.pf[k]
""")
q="""		buf := make([]byte, f.plen)
		if _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
			return
		}
		jobs = append(jobs, job{i: i, buf: buf})
	}
	if len(jobs) < 2 {
		return
	}
"""
assert v.count(q)==1
v=v.replace(q,"""		ids[n] = i
		n++
	}
	if n < 2 {
		return // demand handles the last uncached frame without a throwaway read
	}
	jobs := make([]job, n)
	for k, i := range ids[:n] {
		f := d.hdr.frames[i]
		buf := make([]byte, f.plen)
		if _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
			return
		}
		jobs[k] = job{i: i, buf: buf}
	}
""")
s=s[:i]+v+s[j:]
i=s.index('func (d *authDeltaBody) ReadAt(')
j=s.index('\n// ---- windowed delta bodies',i)
v=s[i:j]
q="""	n := 0
	for n < len(p)"""
assert v.count(q)==1
v=v.replace(q,"""	n, last := 0, -1
	for n < len(p)""")
q="""		if _, ok := d.frames[fi]; !ok && d.cprogs[fi] == nil {
			end := off + int64(len(p)-n)
			last := sort.Search(len(d.hdr.frames), func(i int) bool { return d.hdr.frames[i].tpos >= end }) - 1
			d.prefetchFrames(fi, last)
		}
"""
assert v.count(q)==1
v=v.replace(q,"""		if _, ok := d.frames[fi]; len(d.pf) >= 2 && !ok && d.cprogs[fi] == nil {
			if last < 0 {
				// off advances by exactly the returned bytes added to n.
				end := off + int64(len(p)-n)
				last = sort.Search(len(d.hdr.frames), func(i int) bool { return d.hdr.frames[i].tpos >= end }) - 1
			}
			d.prefetchFrames(fi, last)
		}
""")
b.write_text(s[:i]+v+s[j:])
