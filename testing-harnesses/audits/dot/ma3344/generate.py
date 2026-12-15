from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (d *authDeltaBody) prefetchFrames(');j=s.index('\n// dict rebuilds',i)
v=s[i:j]
q='''	var jobs []job
	for k := sort.SearchInts(d.pf, lo);'''
assert v.count(q)==1
v=v.replace(q,'''    var jobs []job
    lazy:=ma3344Mode.Load()==2
    read:=func(j *job)bool {
        f:=d.hdr.frames[j.i]
        j.buf=make([]byte,f.plen)
        ma3344Reads.Add(1)
        if _,err:=d.blob.ReadAt(j.buf,f.poff);err!=nil&&!(err==io.EOF&&int64(len(j.buf))==f.plen){return false}
        return true
    }
	for k := sort.SearchInts(d.pf, lo);''')
q='''		f := d.hdr.frames[i]
		if _, ok := d.frames[i]'''
assert v.count(q)==1
v=v.replace(q,'		if _, ok := d.frames[i]')
q='''		buf := make([]byte, f.plen)
		if _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
			return
		}
		jobs = append(jobs, job{i: i, buf: buf})
	}
	if len(jobs) < 2 {
		return
	}'''
assert v.count(q)==1
v=v.replace(q,'''        j:=job{i:i}
        if !lazy&&!read(&j){return}
        jobs=append(jobs,j)
    }
    if len(jobs)<2{return}
    if lazy{
        for i:=range jobs{if !read(&jobs[i]){return}}
    }''')
s=s[:i]+v+s[j:]
i=s.index('func (d *authDeltaBody) ReadAt(');j=s.index('\nfunc ',i+1)
v=s[i:j]
q='''	n := 0
	for n < len(p) && off < d.hdr.size {'''
assert v.count(q)==1
v=v.replace(q,'''	n := 0
    useBound:=ma3344Mode.Load()!=0
    endFrame:=-1
	for n < len(p) && off < d.hdr.size {''')
q='''			end := off + int64(len(p)-n)
			last := sort.Search(len(d.hdr.frames), func(i int) bool { return d.hdr.frames[i].tpos >= end }) - 1
			d.prefetchFrames(fi, last)'''
assert v.count(q)==1
v=v.replace(q,'''            if !useBound || len(d.pf)>=2 {
                if !useBound || endFrame<0{
                    end:=off+int64(len(p)-n)
                    ma3344Search.Add(1)
                    endFrame=sort.Search(len(d.hdr.frames),func(i int)bool{return d.hdr.frames[i].tpos>=end})-1
                }
                d.prefetchFrames(fi,endFrame)
            }''')
s=s[:i]+v+s[j:]+'\nvar ma3344Mode atomic.Int32\nvar ma3344Reads,ma3344Search atomic.Int64\n'
b.write_text(s)
