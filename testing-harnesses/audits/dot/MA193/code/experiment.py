from pathlib import Path
p=Path("work/zeros3.go");s=p.read_text()
a=s.index("func verifyPackExactIndex(")
b=s.index("\n\t// Fixed regions.",a)
prefix=s[a:b].split("\n",1)[0]
s=s[:a]+'''var ma193Mode int // lab only

'''+prefix+'''
	var info packInfo
	var f *packFile
	var err error
	if ma193Mode == 0 {
		info, err = ma193BaselineExactInfo(path,nil,entries,bodySHA)
		if err != nil {return info,err}
		f,err=openPackScan(path)
		if err!=nil{return info,err}
		defer f.Close()
	} else {
		f,err=openPackScan(path)
		if err!=nil{return info,err}
		defer f.Close()
		info,err=ma193OpenedExactInfo(path,f,entries,bodySHA)
		if err!=nil{return info,err}
	}
'''+s[b:]
a=s.index('var ma193Mode')
s=s[:a]+'''func ma193BaselineExactInfo(path string, f *packFile, entries []packEntry, bodySHA [32]byte) (packInfo,error) {
	var info packInfo
	var got []packEntry
	var err error
	if f==nil {info,got,err=statPackFile(path)} else {info,got,err=statOpenedPack(path,f)}
	if err != nil {return info,err}
	if len(got) != len(entries) || info.id != hex.EncodeToString(bodySHA[:]) {
		return info, errors.New("pack: staged index disagrees with the records written")
	}
	for i := range got {
		if got[i] != entries[i] || entries[i].codec != packCodecRaw {
			return info, errors.New("pack: staged index disagrees with the records written")
		}
	}
	return info,nil
}

var ma193Mismatch = errors.New("ma193 lab: compare with baseline on unexpected ledger")

// ma193OpenedExactInfo validates the same index through the same descriptor.
// No row is borrowed from the writer until it compared equal.
func ma193OpenedExactInfo(path string, f *packFile, entries []packEntry, expected [32]byte) (packInfo,error) {
	if ma193Mode==1 {return ma193BaselineExactInfo(path,f,entries,expected)}
	st,e:=f.Stat()
	if e!=nil{return packInfo{},e}
	info:=packInfo{path:path,size:st.Size()}
	var seen map[[32]byte]struct{}
	var slots []uint32
	body,e:=scanPackLayout(f,st.Size(),nil,func(n uint64) {
		info.records=int(n)
		if n!=uint64(len(entries)) {return}
		if ma193Mode==2 {seen=make(map[[32]byte]struct{},n);return}
		slots=make([]uint32,1<<bits.Len(uint(2*n)))
	},func(i uint64,e *packEntry)error {
		if info.records!=len(entries)||i>=uint64(len(entries))||*e!=entries[i]||e.codec!=packCodecRaw{return ma193Mismatch}
		if seen!=nil{
			if _,ok:=seen[e.sha];ok{return fmt.Errorf("pack: index entry %d repeats chunk %x",i,e.sha)}
			seen[e.sha]=struct{}{}
		} else {
			mask:=uint64(len(slots)-1)
			key:=binary.BigEndian.Uint64(e.sha[:8])
			for k:=((key*0x9e3779b97f4a7c15)>>1)&mask;;k=(k+1)&mask {
				if slots[k]==0 {slots[k]=uint32(i)+1;break}
				if entries[slots[k]-1].sha==e.sha {return fmt.Errorf("pack: index entry %d repeats chunk %x",i,e.sha)}
			}
		}
		info.count(e)
		return nil
	})
	if e==ma193Mismatch {return ma193BaselineExactInfo(path,f,entries,expected)}
	if e!=nil{return packInfo{},e}
	info.id=hex.EncodeToString(body[:])
	if body!=expected || info.records!=len(entries){return info,errors.New("pack: staged index disagrees with the records written")}
	return info,nil
}

'''+s[a:]
p.write_text(s)
