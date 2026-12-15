from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def edit(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
edit("type segScan struct {","type segScan struct {\n unitCandidates []int\n unitsChecked bool")
edit("var sc segScan\n\tf, err := os.Open(path)","var sc segScan\n sc.unitsChecked=ma3328Collect.Load()\n f, err := os.Open(path)")
edit('''		sum := sha256.Sum256(buf[lo+int(rh) : lo+int(rh)+int(e.stored)])''','''        payload:=buf[lo+int(rh) : lo+int(rh)+int(e.stored)]
		sum := sha256.Sum256(payload)''')
edit('''		e.off = uint64(sc.valid) + uint64(rh)
		sc.entries = append(sc.entries, e)''','''		e.off = uint64(sc.valid) + uint64(rh)
        if sc.unitsChecked&&len(payload)>=txnFixedBytes&&string(payload[:4])==txnMagic{
            sc.unitCandidates=append(sc.unitCandidates,len(sc.entries))
        }
		sc.entries = append(sc.entries, e)''')
edit('''			us, err = readTxnUnits(path, sc.entries, key, tag)''','''			us, err = ma3328ScanUnits(path, sc, key, tag)''')
i=s.index("func readTxnUnits(");j=s.index("\n// =============================================================================",i)
v=s[i:j]
def fix(a,b):
    global v
    assert v.count(a)==1,a
    v=v.replace(a,b)
fix('''	f, err := os.Open(path)''','''    return ma3328ReadUnits(path,entries,nil,false,key,tag)
}
func ma3328ScanUnits(path string,sc segScan,key []byte,tag [16]byte)([]txnUnit,error) {
    return ma3328ReadUnits(path,sc.entries,sc.unitCandidates,sc.unitsChecked,key,tag)
}
func ma3328ReadUnits(path string,entries []packEntry,candidates []int,known bool,key []byte,tag [16]byte)([]txnUnit,error){
	f, err := os.Open(path)''')
fix('''	for _, e := range entries {''','''    var magicReads int64
    defer func(){if magicReads>0{ma3328MagicReads.Add(magicReads)}}()
    count:=len(entries)
    if known{count=len(candidates)}
    for k:=0;k<count;k++{
        i:=k
        if known{
            i=candidates[k]
            if i>=len(entries){break} // validated prefix may have been cut at a duplicate
        }
        e:=entries[i]''')
fix('''		if _, err := f.ReadAt(magic[:], int64(e.off)); err != nil {
			return nil, err
		}
		if string(magic[:]) != txnMagic {
			continue
		}''','''        if !known{
            magicReads++
            if _,err:=f.ReadAt(magic[:],int64(e.off));err!=nil{return nil,err}
            if string(magic[:])!=txnMagic{continue}
        }''')
s=s[:i]+v+s[j:]
s+='\nvar ma3328Collect atomic.Bool\nvar ma3328MagicReads atomic.Int64\n'
b.write_text(s)
