from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b,n=1):
 global s
 assert s.count(a)==n,(a,s.count(a));s=s.replace(a,b)
rep('fastSpillSaved int64\n}', 'fastSpillSaved int64\n scopedSortWriter []byte\n}')
rep('cap(m.fastSpillBuf) + 2*cap(m.fastSpillTab)))','cap(m.fastSpillBuf) + 2*cap(m.fastSpillTab)+cap(m.scopedSortWriter)))')
rep('m.fastSpillBuf=nil; m.fastSpillTab=nil','m.fastSpillBuf=nil; m.fastSpillTab=nil; m.scopedSortWriter=nil')
rep('if w.own != nil {\n\t\treturn &w.own\n\t}\n\treturn &w.r.m.scratch','if w.own != nil {\n\t\treturn &w.own\n\t}\n if w.r.compress && cap(w.r.m.scopedSortWriter)>0{return &w.r.m.scopedSortWriter}\n\treturn &w.r.m.scratch')
rep('return int(min(max(x.m.avail()/int64(4*(1+x.m.merges)*x.m.size), 2), 128))','page:=max(x.m.size,cap(x.m.scopedSortWriter))\n return int(min(max(x.m.avail()/int64(4*(1+x.m.merges)*page), 2), 128))')
rep('func (x *bagSort) join(n int) error {\n\tpage, err := x.m.page(1)','func (x *bagSort) join(n int) error {\n page,err:=x.m.page(max(1,cap(x.m.scopedSortWriter)))')
s+='''\n// test-only policy: preserve query-global page size. All additional scratch
// is admitted before operators start; only immutable sort writer uses it.
func enableScoped5421(m *bagMem)bool{
 if m.most<=0||m.limit<1<<20{return false}
 size:=int(min(int64(65536),max(int64(16384),m.limit/64)))
 size=size/4096*4096
 const slots=4096
 if !m.take(int64(2*size+2*slots)){return false}
 m.fastSpillBuf=make([]byte,size)
 m.fastSpillTab=make([]uint16,slots)
 m.scopedSortWriter=make([]byte,0,size)
 return true
}
'''
p.write_text(s)
