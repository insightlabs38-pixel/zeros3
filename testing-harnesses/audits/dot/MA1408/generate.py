from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
i=s.index('func verifyPackFileSeed(')
a='''	f, err := openPackScan(path)
	if err != nil {'''
j=s.index(a,i)
s=s[:j]+'''    return ma1408VerifyContents(path,info,entries,accept,damaged,seed)
}
func ma1408VerifyContents(path string,info packInfo,entries []packEntry,accept func(packEntry,[]byte,[]byte)bool,damaged func(string,int,packEntry,error),seed bool)(packInfo,[]packEntry,error){
'''+s[j:]
i=s.index('func verifyPackFileSeed(')
s=s[:i]+'''var ma1408ExpectedIndex atomic.Bool
var ma1408VerifiedEntries atomic.Int64

func ma1408VerifyExpected(path string, expected []packEntry, digest [32]byte)(packInfo,error){
    f,e:=openPackScan(path)
    if e!=nil{return packInfo{},e}
    defer f.Close()
    st,e:=f.Stat()
    if e!=nil{return packInfo{},e}
    var seen packDigestSet
    count:=0
    got,e:=scanPackLayout(f,st.Size(),nil,func(n uint64){seen.reset(n)},func(i uint64,item *packEntry)error{
       if i>=uint64(len(expected))||*item!=expected[i]{return errors.New("staged index no longer matches expected entries")}
       seen.add(&item.sha)
       count++
       return nil
    })
    if e==nil{e=seen.check(count,func(k int)*[32]byte{return &expected[k].sha})}
    if e!=nil{return packInfo{},e}
    if count!=len(expected)||got!=digest{return packInfo{},errors.New("staged index or body digest no longer matches writer")}
    info:=newPackInfo(hex.EncodeToString(digest[:]),path,st.Size(),expected)
    result,_,e:=ma1408VerifyContents(path,info,expected,nil,nil,false)
    if e==nil{ma1408VerifiedEntries.Add(int64(count))}
    return result,e
}

'''+s[i:]
i=s.index('func (s *Store) carryLivePacksOnce(')
a='''if enc.verifiedRaw {
			info, err = s.publishCheckedPack(sp.t, sp.path, sp.entries, sp.checked, sp.proof)
		} else {'''
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''if enc.verifiedRaw {
			info, err = s.publishCheckedPack(sp.t, sp.path, sp.entries, sp.checked, sp.proof)
        }else if enc.isolate&&ma1408ExpectedIndex.Load(){
          proof,e:=os.Stat(sp.path)
          if e!=nil{return nil,e}
          proofInfo,e:=ma1408VerifyExpected(sp.path,sp.entries,sp.hash)
          if e!=nil{return nil,fmt.Errorf("%w; nothing was removed",e)}
          info,err=s.publishCheckedPack(sp.t,sp.path,sp.entries,proofInfo,proof)
		} else {''',1)
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1406/src/ma1406_parallel_proofs_test.go').read_text().replace('MA1406','MA1408').replace('ParallelProofs','VerifiedIndex')
t=t.replace('ma1406ParallelVerify','ma1408ExpectedIndex')
t=t.replace('ma1406ProofNS.Store(0)\n\t\t\t\t\tma1406ProofPacks.Store(0)','ma1408VerifiedEntries.Store(0)')
t=t.replace('packs := ma1406ProofPacks.Load()','verified:=ma1408VerifiedEntries.Load()').replace('if mode == 1 && packs < 2 {','if mode==1&&verified<=0{').replace('t.Fatal("parallel proofs inactive", packs)','t.Fatal("expected-index proof inactive",verified)')
t=t.replace('proof_ns=%d proof_packs=%d", c.name, mode, pair, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, ma1406ProofNS.Load(), packs)','verified_index_entries=%d",c.name,mode,pair,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,verified)')
assert 'ma1406' not in t
(p/'src/ma1408_verified_index_test.go').write_text(t)
