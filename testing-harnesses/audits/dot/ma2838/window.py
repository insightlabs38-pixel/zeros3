#!/usr/bin/env python3
from pathlib import Path
import sys
a,out=sys.argv[1:]
s=Path(a).read_text()
p=s.index('func main()')
helper='''const idxWindow=4096
type windowSlot struct {
	page int64
	age uint64
	n int
	payload [idxWindow]byte
}
type windowReader struct {
	f *os.File
	now uint64
	calls int
	slots [8]windowSlot
}
func (r *windowReader) pageAt(page int64) *windowSlot {
	r.now++
	victim:=&r.slots[0]
	for i:=range r.slots {
		v:=&r.slots[i]
		if v.age>0 && v.page==page {
			v.age=r.now
			return v
		}
		if v.age<victim.age {victim=v}
	}
	n,e:=r.f.ReadAt(victim.payload[:],page*idxWindow)
	if e!=nil && e!=io.EOF {must(e)}
	r.calls++
	victim.age,victim.n,victim.page=r.now,n,page
	return victim
}
func (r *windowReader) read(dst []byte, off int64) {
	for len(dst)>0 {
		s:=r.pageAt(off/idxWindow)
		pos:=int(off%idxWindow)
		if pos>=s.n {panic("short cache window")}
		got:=copy(dst,s.payload[pos:s.n])
		dst=dst[got:]
		off+=int64(got)
	}
}

'''
s=s[:p]+helper+s[p:]
s=s.replace('"hash/crc32"','"hash/crc32"\n\t"io"')
s=s.replace('source, arm, pair := os.Args[1], os.Args[2], os.Args[3]', '''source, arm, pair, shape := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	cached:=arm=="stock-window"||arm=="raw40-window"
	raw:=arm=="raw40-direct"||arm=="raw40-window"''')
s=s.replace('if arm == "stock" {','if !raw {').replace('} else if arm == "raw40" {','} else {')
s=s.replace('''	} else {
		panic("unknown arm")
	}
	defer f.Close()''','''	}
	defer f.Close()''')
s=s.replace('var s uint64 = 806','var s uint64 = 806\n\tcenter:=0')
s=s.replace('q[i] = int(s % uint64(n))','''q[i] = int(s % uint64(n))
		if shape=="clustered" {
			if i%16==0 {center=q[i]}
			q[i]=max(0,min(n-1,center+int(s%129)-64))
		}''')
s=s.replace('var result uint64','var result uint64\n\tindexCalls:=0\n\tcache:=windowReader{f:f}')
a=s.index('\t\tgot, e := f.ReadAt(field[:width]')
b=s.index('\t\to := body[:observed.stored]',a)
s=s[:a]+'''		off:=int64(start+i*width)
		if cached {
			cache.read(field[:width],off)
		} else {
			got,e:=f.ReadAt(field[:width],off);must(e)
			if got!=width {panic("short row")}
			indexCalls++
		}
		var observed row
		if !raw {observed=stock(field[:width],0)} else {observed=raw40(field[:width],0)}
'''+s[b:]
s=s.replace('got, e = f.ReadAt(o, int64(observed.off))','got, e := f.ReadAt(o, int64(observed.off))')
s=s.replace('MA2837 pack=%s rows=%d arm=%s pair=%s probes=%d exact=%x bytes=%d disk=%d cpu=%d wall=%d','MA2838 pack=%s rows=%d shape=%s arm=%s pair=%s probes=%d exact=%x bytes=%d disk=%d index_reads=%d cpu=%d wall=%d')
s=s.replace('x.hash, n, arm, pair, probes, result, st.Size(), blocks(f), cpu, wall','x.hash,n,shape,arm,pair,probes,result,st.Size(),blocks(f),indexCalls+cache.calls,cpu,wall')
Path(out).write_text(s)
