"""Compare validated raw bounds and compact query directories on MA1931."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func openAuthSimilarityRunScratch(')
j=s.index('// lookup bounds reads',i)
v=s[i:j]
v=v.replace('func openAuthSimilarityRunScratch(', 'var ma1935Mode int // overridden by an isolated native test child\n\nfunc openAuthSimilarityRunScratch(',1)
a=v.index('\tif scratch == nil {\n\t\tr.directory =')
b=v.index('\tif prev != r.count',a)
v=v[:a]+''' compactDir := ma1935Mode==2 && scratch==nil && layout.prefix==16
 decode := ma1935Mode==0 || scratch==nil && !compactDir
 if decode {
  if scratch==nil{r.directory=make([]uint32,dirBytes/4)}else{
   if cap(scratch.typed)<dirBytes/4{scratch.typed=make([]uint32,dirBytes/4)}
   r.directory=scratch.typed[:dirBytes/4]
  }
 }
 var prev uint32
 for i:=range dirBytes/4{
  off:=binary.LittleEndian.Uint32(directory[i*4:])
  if off<prev || off>r.count || i==0&&off!=0{
   return nil,fmt.Errorf("%w: bucket directory at %d",errAuthSimilarityRun,i)
  }
  if decode{r.directory[i]=off}
  prev=off
 }
'''+v[b:]
old='''for bucket := 0; bucket+1 < len(r.directory); bucket++ {
		start, end := r.directory[bucket], r.directory[bucket+1]'''
assert v.count(old)==1
v=v.replace(old,'''var end uint32
 for bucket:=0;bucket+1<dirBytes/4;bucket++{
  start:=end
  if decode {end=r.directory[bucket+1]} else {end=binary.LittleEndian.Uint32(directory[(bucket+1)*4:])}''')
old='sha.Sum(r.digest[:0])'
assert v.count(old)==1
v=v.replace(old,old+'\n if compactDir{r.ma1934Directory=ma1935CompactRaw(directory)}')
s=s[:i]+v+s[j:]
hook='func (d *ma1934Dir) at('
assert s.count(hook)==1
s=s.replace(hook,'''func ma1935CompactRaw(raw []byte) *ma1934Dir {
 n:=len(raw)/4
 d:=&ma1934Dir{base:make([]uint32,(n+255)/256),local:make([]uint16,n)}
 for block:=range d.base{
  lo,hi:=block*256,min(block*256+256,n)
  base:=binary.LittleEndian.Uint32(raw[4*lo:])
  d.base[block]=base
  if binary.LittleEndian.Uint32(raw[4*(hi-1):])-base>65535{
   if d.overflow==nil{d.overflow=map[uint64][]uint32{}}
   wide:=make([]uint32,hi-lo)
   for i:=lo;i<hi;i++{wide[i-lo]=binary.LittleEndian.Uint32(raw[4*i:])}
   d.overflow[uint64(block)]=wide
  }else{
   for i:=lo;i<hi;i++{d.local[i]=uint16(binary.LittleEndian.Uint32(raw[4*i:])-base)}
  }
 }
 return d
}

'''+hook,1)
# Do not compact generic stock callers, including those that read .directory directly.
s=s.replace('compactDir := ma1935Mode==2 && scratch==nil && layout.prefix==16','compactDir := ma1935Mode==2 && scratch!=nil && scratch.ma1935Retain && layout.prefix==16')
s=s.replace('type authSimilarityOpenScratch struct {','type authSimilarityOpenScratch struct {\nma1935Retain bool',1)
s=s.replace('decode := ma1935Mode==0 || scratch==nil && !compactDir','decode := ma1935Mode==0 || scratch==nil || scratch.ma1935Retain && !compactDir')
s=s.replace('if scratch == nil {\n\t\tr.directory', 'if scratch == nil {\n\t\tr.directory') # unchanged
old='if scratch != nil {\n\t\tr.directory = nil\n\t}'
assert s.count(old)==1
s=s.replace(old,'if scratch != nil && !scratch.ma1935Retain {\n r.directory=nil\n }',1)
old='run, err = openVerifiedAuthSimilarityRun(f, report, desc)'
assert s.count(old)==1
s=s.replace(old,'''if ma1935Mode==2 && desc.Postings>=245760{
    retained:=authSimilarityOpenScratch{ma1935Retain:true}
    run,err=openVerifiedAuthSimilarityRunScratch(f,report,desc,&retained)
   }else{run, err = openVerifiedAuthSimilarityRun(f, report, desc)}''',1)
p.write_text(s)
