from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='func (s *Store) carryLivePacksOnce('
i=s.index(a)
s=s[:i]+'''var ma1406ParallelVerify atomic.Bool
var ma1406ProofNS,ma1406ProofPacks atomic.Int64

'''+s[i:]
i=s.index(a)
a='''	for _, sp := range staged {
		var info packInfo
		var err error
		if enc.verifiedRaw {'''
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''   parallelProof:=ma1406ParallelVerify.Load()&&enc.isolate&&!enc.verifiedRaw&&len(staged)>1
   if parallelProof{
     start:=time.Now()
     errs:=make([]error,len(staged))
     parallelFor(len(staged),2,1,func(i int){
        sp:=&staged[i]
        proof,e:=os.Stat(sp.path)
        if e!=nil{errs[i]=e;return}
        info,observed,e:=verifyPackFile(sp.path)
        if e!=nil{errs[i]=e;return}
        if !slices.Equal(observed,sp.entries)||!sameSealedPack(sp.path,proof){
          errs[i]=errors.New("pack: staged file changed during prepublication verification")
          return
        }
        sp.checked,sp.proof=info,proof
     })
     ma1406ProofNS.Add(time.Since(start).Nanoseconds())
     ma1406ProofPacks.Add(int64(len(staged)))
     for _,e:=range errs{if e!=nil{return nil,fmt.Errorf("%w; nothing was removed",e)}}
   }
	for _, sp := range staged {
		var info packInfo
		var err error
		if enc.verifiedRaw || parallelProof {''',1)
(p/'src/zeros3.go').write_text(s)
