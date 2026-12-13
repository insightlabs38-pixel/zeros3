from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
p=s.index('func verifyPackFileSeed(')
q=s.index('\n}\n',p)+3
f=s[p:q]
at='''	f, err := openPackScan(path)
	if err != nil {
		if damaged != nil {
			damaged("pack-read", -1, packEntry{}, err)'''
assert f.count(at)==1
f=f.replace(at,'''	return verifyPackRecords(path, info, entries, accept, damaged, seed)
}

// verifyPackRecords decodes and proves every record and the physical body
// using index rows already validated by the calling opener.
func verifyPackRecords(path string,info packInfo,entries []packEntry,accept func(packEntry,[]byte,[]byte)bool,damaged func(string,int,packEntry,error),seed bool)(packInfo,[]packEntry,error){
'''+at)
s=s[:p]+f+s[q:]
p=s.index('// verifyPackExact gates publication')
f="""var ma2813ReuseExpected = os.Getenv("MA2813_MODE")=="expected"

// statPackExpected checks the same layout, duplicate rule, and full index
// equality while filling no second rec slice. The actual footer identity
// remains the body hash that the record verifier must confirm.
func statPackExpected(path string,expected []packEntry)(packInfo,error){
	f,e:=openPackScan(path)
	if e!=nil{return packInfo{},e}
	defer f.Close()
	st,e:=f.Stat()
	if e!=nil{return packInfo{},e}
	disagree:=errors.New("pack: staged index disagrees with the records written")
	var seen packDigestSet
	n:=0
	sum,e:=scanPackLayout(f,st.Size(),nil,func(c uint64){seen.reset(c)},func(i uint64,r *packEntry)error{
		if i>=uint64(len(expected)) || expected[i]!=*r{return disagree}
		seen.add(&r.sha)
		n++
		return nil
	})
	if e==nil {e=seen.check(n,func(i int)*[32]byte{return &expected[i].sha})}
	if e!=nil{return packInfo{},e}
	if n!=len(expected){return packInfo{},disagree}
	return newPackInfo(hex.EncodeToString(sum[:]),path,st.Size(),expected),nil
}

"""
s=s[:p]+f+s[p:]
p=s.index('func (s *Store) publishPackExact(')
q=s.index('\n}\n',p)+3
f=s[p:q]
o='''		info, err = verifyPackExact(staged, entries, *bodySHA)
	} else {'''
n='''		info, err = verifyPackExact(staged, entries, *bodySHA)
	} else if ma2813ReuseExpected && bodySHA!=nil && !ingestAblate.fullVerify {
		info,err=statPackExpected(staged,entries)
		if err==nil {
			info,_,err=verifyPackRecords(staged,info,entries,nil,nil,false)
		}
	} else {'''
assert f.count(o)==1
Path(dst).write_text(s[:p]+f.replace(o,n)+s[q:])
