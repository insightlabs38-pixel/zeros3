from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repSSDecodeRange(');b=s.index('// Port source:',a)
q=s[a:b]
x=q.index('	// physical offsets');y=q.index('	cur :=',x)
q=q[:x]+'''	first:=0
	var startPos,rowsBefore int64
	if ma798Cursor{
		if off>=dataEnd{
			first=len(rec.Blocks)
			startPos=dataEnd
		}else{
			for first<len(rec.Blocks){
				bl:=&rec.Blocks[first]
				next:=startPos+int64(bl.CSize)+repSStrailerLen
				if next>off{break}
				startPos=next
				rowsBefore+=int64(bl.Entries)
				first++
			}
		}
	}else{
'''+q[x:y].replace('first := sort.Search','first = sort.Search')+'''		startPos=starts[first]
	}
'''+q[y:]
old='''		var r0 int64
		for i := 0; i < first; i++ {
			r0 += int64(rec.Blocks[i].Entries)
		}'''
new='''		r0:=rowsBefore
		if !ma798Cursor{
			for i:=0;i<first;i++{r0+=int64(rec.Blocks[i].Entries)}
		}'''
assert q.count(old)==1 and q.count('pos := starts[first]')==1
q=q.replace(old,new).replace('pos := starts[first]','pos := startPos')
p.unlink();p.write_text(s[:a]+'var ma798Cursor bool\n\n'+q+s[b:])
