from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1405/src/zeros3.go').read_text()
a='var ma1405SizedProof atomic.Bool\n\n'
assert s.count(a)==1
s=s.replace(a,'')
a='''storedCap,logicalCap:=maxPackedChunkBytes,maxPackedChunkBytes
 if ma1405SizedProof.Load(){
   // statPackFile already checked every indexed codec and size.
   storedCap,logicalCap=0,0
   for _,e:=range entries{
      storedCap=max(storedCap,int(e.stored))
      if e.codec!=packCodecRaw{logicalCap=max(logicalCap,int(e.logical))}
   }
 }
 payload:=make([]byte,storedCap)'''
b='''// The index has already validated every codec and size. Borrow only
    // enough scratch for the largest record actually present in this pack.
    var storedCap, logicalCap int
    for _,e:=range entries{
       storedCap=max(storedCap,int(e.stored))
       if e.codec!=packCodecRaw{logicalCap=max(logicalCap,int(e.logical))}
    }
    payload:=make([]byte,storedCap)'''
assert s.count(a)==1
s=s.replace(a,b)
assert 'ma1405' not in s
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1405/src/ma1405_pack_proof_test.go').read_text().replace('MA1405','MA1410').replace('ProofBuffers','ProofOwnership')
t=t.replace('"runtime"\n','').replace('"time"\n','')
a='''		f, rec, e := verifyPackFile(p.path)'''
assert t.count(a)==1
t=t.replace(a,'f,rec,e:=loadPackFile(p.path)')
i=t.index('defer ma1405SizedProof.Store(false)')
j=t.index('\n\t\t})',i)
t=t[:i]+'''for _,xf:=range expectedFiles{
        f,items,e:=verifyPackFile(xf.path);mustOK(t,e)
        if f.id!=xf.id||!slices.Equal(items,xf.entries){t.Fatal("file proof and validated index disagree")}
      }
      t.Logf("MA1410 shape=%s proved_packs=%d",c.name,len(expectedFiles))'''+t[j:]
(p/'src/ma1410_pack_proof_test.go').write_text(t)
