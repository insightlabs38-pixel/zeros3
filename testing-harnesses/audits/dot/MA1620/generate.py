from pathlib import Path
r=Path(__file__).resolve().parent
g=r.parent/'ma1618'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
x='''	partRefs []chunkRef
}'''
assert s.count(x)==1
s=s.replace(x,'''	partRefs []chunkRef
	partMemos [4]ma1619Memo
	partNext int
}''')
a=s.index('func (s *Store) multipartPageRefs(')
b=s.index('const multipartAdoptFeature',a)
t=s[a:b]
t='''var ma1619Slots int
var ma1619Reads atomic.Int64
type ma1619Memo struct{ref string; size int64; refs []chunkRef}
'''+t
x='''	if in := s.replayIn; in != nil && in.partPage == ref && in.partSize == size {
		return in.partRefs, nil
	}'''
assert t.count(x)==1
t=t.replace(x,x+'''
	if in:=s.replayIn;in!=nil&&ma1619Slots>0 {
		for _,memo:=range in.partMemos[:ma1619Slots]{
			if memo.ref==ref&&memo.size==size {
				in.partPage,in.partSize,in.partRefs=ref,size,memo.refs
				return memo.refs,nil
			}
		}
	}''')
x='''		path := filepath.Join(dir, hex.EncodeToString(sum[:]))'''
assert t.count(x)==1
t=t.replace(x,x+'\n\t\tma1619Reads.Add(1)')
x='''		in.partPage, in.partSize, in.partRefs = ref, size, refs'''
assert t.count(x)==1
t=t.replace(x,x+'''
		if ma1619Slots>0 && len(refs)<=4096 {
			in.partMemos[in.partNext]=ma1619Memo{ref:ref,size:size,refs:refs}
			in.partNext=(in.partNext+1)%ma1619Slots
		}''')
p.write_text(s[:a]+t+s[b:])
