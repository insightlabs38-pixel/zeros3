from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func scanJournalGroups(');b=s.index('func openGroupedJournal(',a);f=s[a:b]
f=f.replace('var group []byte','var scratch []byte',1)
x='''		if cap(group) < size {
			group = make([]byte, 0, size)
		}
		group = group[:size]
		if _, err := io.ReadFull(r, group); err != nil {
			return sc, pos, applyErr, err
		}'''
y='''		// A small group already in the read buffer may be verified and
		// consumed there. Applications that retain records still clone.
		var group []byte
		borrow:=size<=r.Size()
		if borrow {
			var err error
			group,err=r.Peek(size)
			if err!=nil{
				if err==io.EOF&&len(group)>0 {err=io.ErrUnexpectedEOF}
				return sc,pos,applyErr,err
			}
		} else {
			if cap(scratch)<size {scratch=make([]byte,size)}
			group=scratch[:size]
			if _,err:=io.ReadFull(r,group);err!=nil{return sc,pos,applyErr,err}
		}'''
assert x in f;f=f.replace(x,y,1).replace('''		sc.Frames += count''','''		if borrow {r.Discard(size)}
		sc.Frames += count''',1)
p.write_text(s[:a]+f+s[b:])
