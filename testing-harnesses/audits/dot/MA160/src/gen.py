#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in ('base','early','sized','64k','direct','combined')
a=s.index('func journalBlockHashes(')
b=s.index('\n// journalLastCRC',a)
q=s[a:b]
def sub(x,y):
 global q
 assert q.count(x)==1,x
 q=q.replace(x,y)
if mode in ('early','combined'):
 sub('todo := make(chan int, len(out))','''if reuse == len(out) { return out,nil }
	todo := make(chan int, len(out)-reuse)''')
if mode in ('sized','64k','direct','combined'):
 sub('buf := make([]byte, 1<<20)','var buf []byte')
 old='''if n, err := io.CopyBuffer(h, io.NewSectionReader(f, off, size), buf); err != nil || n != size {
					errs[w] = cmp.Or(err, io.ErrUnexpectedEOF)
					return
				}'''
 cap='64 << 10' if mode=='64k' else '1 << 20'
 new=f'''if size>0 {{
						want:=int(min(size,{cap}))
						if cap(buf)<want {{buf=make([]byte,want)}}
						if n,err:=io.CopyBuffer(h,io.NewSectionReader(f,off,size),buf[:want]);err!=nil||n!=size{{
							errs[w]=cmp.Or(err,io.ErrUnexpectedEOF)
							return
						}}
					}}'''
 if mode=='direct':
  new=f'''if size>0 {{
						want:=int(min(size,{cap}))
						if cap(buf)<want{{buf=make([]byte,want)}}
						if size<=64<<10 {{
							n,e:=f.ReadAt(buf[:want],off)
							if e==io.EOF{{e=nil}}
							if e!=nil||n!=want{{
								errs[w]=cmp.Or(e,io.ErrUnexpectedEOF);return
							}}
							h.Write(buf[:want])
						}}else if n,err:=io.CopyBuffer(h,io.NewSectionReader(f,off,size),buf[:want]);err!=nil||n!=size{{
							errs[w]=cmp.Or(err,io.ErrUnexpectedEOF);return
						}}
					}}'''
 sub(old,new)
if len(sys.argv)>3 and sys.argv[3]=='study':
 print(q.replace('func journalBlockHashes(', 'func block'+mode.replace('64k','small')+'160('))
else:
 out=s[:a]+q+s[b:]
 if mode=='combined':
  x=out.index('func journalCheckpointDigest(')
  y=out.index('\n// ===',x)
  w=out[x:y]
  old='n, err := io.CopyBuffer(h, io.NewSectionReader(f, 0, end), make([]byte, 1<<20))'
  assert w.count(old)==1
  w=w.replace(old,'''var n int64
	if end>0 {
		n,err=io.CopyBuffer(h,io.NewSectionReader(f,0,end),make([]byte,min(end,1<<20)))
	}''')
  out=out[:x]+w+out[y:]
 sys.stdout.write(out)
