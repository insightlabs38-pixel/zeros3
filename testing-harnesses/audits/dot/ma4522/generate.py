from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:]);s=src.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a='Indexes []repIndex\n}'
one(a,'Indexes []repIndex\n\tconcatStarts []int64 // parsed, immutable sparse member offsets; not on wire\n}')
a='''	if err := rep.validate(lim); err != nil {
		return nil, err
	}
	return rep, nil
}'''
assert s.count(a)==1
one(a,'''	if err := rep.validate(lim); err != nil {
		return nil, err
	}
	if rep.Kind==repKindConcat && len(rep.Members)>=256 {
		var pos int64
		rep.concatStarts=make([]int64,0,(len(rep.Members)-1)/repConcatStartStep)
		for i,m:=range rep.Members{
			if i>0 && i%repConcatStartStep==0{rep.concatStarts=append(rep.concatStarts,pos)}
			pos+=m.Size
		}
	}
	return rep, nil
}''')
a='cost := 4*size + 256 // parsed members are several times their wire size'
one(a,'cost := 4*size + 256 + 8*int64(cap(rep.concatStarts)) // parsed members, plus owned sparse offsets')
a='''// concatRangeSupported reports whether every member overlapping the range is a
// stored component (a derived member needs a child reconstruction: use CDC).
func concatRangeSupported(rep *repObject, off, end int64) bool {
	pos := int64(0)
	for i := range rep.Members {
		m := &rep.Members[i]
		if pos < end && pos+m.Size > off && m.Role != repStored {
			return false
		}
		pos += m.Size
	}
	return true
}'''
one(a,'''const repConcatStartStep=32

func repConcatStart(rep *repObject, off int64)(int,int64){
	if len(rep.concatStarts)==0 || off<rep.concatStarts[0] {return 0,0}
	j:=sort.Search(len(rep.concatStarts),func(i int)bool{return rep.concatStarts[i]>off})-1
	return (j+1)*repConcatStartStep,rep.concatStarts[j]
}

// concatRangeSupported reports whether every member overlapping the range is stored.
func concatRangeSupported(rep *repObject, off, end int64) bool {
	i,pos:=repConcatStart(rep,off)
	for ;i<len(rep.Members)&&pos<end;i++{
		m:=&rep.Members[i]
		if pos+m.Size>off&&m.Role!=repStored{return false}
		pos+=m.Size
	}
	return true
}''')
a='''func concatReadRange(c *repCall, off, n int64, w io.Writer) error {
	end := off + n
	pos := int64(0)
	for i := range c.Rep.Members {'''
one(a,'''func concatReadRange(c *repCall, off, n int64, w io.Writer) error {
	end := off + n
	i,pos:=repConcatStart(c.Rep,off)
	for ;i<len(c.Rep.Members);i++{''')
out.write_text(s)
