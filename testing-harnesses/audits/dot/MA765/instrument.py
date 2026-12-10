from pathlib import Path
p=Path("ma765/source/zeros3.go")
s=p.read_text()
a=s.index("func scanJournalGroups(")
b=s.index("func openGroupedJournal(",a)
d=s[a:b]
assert d.count("var group []byte")==1
d=d.replace("var group []byte","var scratch []byte")
i=d.index('\t\tif cap(group) < size {')
j=d.index('\n\t\tnext, ok := journalCheckGroup',i)
d=d[:i]+'''		var group []byte
		borrow := ma765Borrow && !keep && apply==nil && r.Buffered()>=size
		if borrow {
			var e error
			group,e=r.Peek(size)
			if e!=nil{return sc,pos,applyErr,e}
		} else {
			if cap(scratch)<size{scratch=make([]byte,0,size)}
			scratch=scratch[:size]
			group=scratch
			if _,err:=io.ReadFull(r,group);err!=nil{return sc,pos,applyErr,err}
		}
		if ma765Count {
			ma765Total+=int64(size)
			if borrow{ma765Resident+=int64(size)}
		}'''+d[j:]
p1="\t\tif apply != nil && applyErr == nil {"
assert d.count(p1)==1
d=d.replace(p1,'''		if borrow {
			if _,e:=r.Discard(size);e!=nil{return sc,pos,applyErr,e}
		}
'''+p1)
p.write_text(s[:a]+'''var ma765Borrow,ma765Count bool
var ma765Total,ma765Resident int64

'''+d+s[b:])
