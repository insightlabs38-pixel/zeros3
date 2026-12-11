from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
a='type packEncoding struct {'
assert s.count(a)==1
s=s.replace(a,a+'''
    // offlineRepack comes from the exclusive repackStore command wrapper.
    offlineRepack bool''')
a='''enc.isolate = true
	err := s.replacePacksLive(sel, live, opt.TargetBytes, enc, &res)'''
assert s.count(a)==1
i=s.index(a)
assert s.index('func (s *Store) repack(rr reachabilityResult, opt repackOptions)')<i
s=s.replace(a,'''enc.isolate = true
    enc.offlineRepack = opt.offlineRepack
	err := s.replacePacksLive(sel, live, opt.TargetBytes, enc, &res)''')
assert s.count('enc.offlineRepack = opt.offlineRepack')==1
a='type repackOptions struct {'
assert s.count(a)==1
s=s.replace(a,a+"\n offlineRepack bool // set only under the repackStore lock")
a='return store.repack(rr, opt)'
assert s.count(a)==1
s=s.replace(a,'opt.offlineRepack = true\n return store.repack(rr, opt)')
assert s.count('opt.offlineRepack = true')==1
i=s.index('func (s *Store) carryLivePacksOnce(')
a='info, err = s.publishPack(sp.t, sp.path, sp.entries)'
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''if enc.offlineRepack {
                 // The stage already computed its exact body hash. The
                 // existing helper uses it only for all-raw output.
                 info,err=s.publishPackExact(sp.t,sp.path,sp.entries,&sp.hash)
            }else{info,err=s.publishPack(sp.t,sp.path,sp.entries)}''',1)
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1409/src/ma1409_raw_repack_proof_test.go').read_text().replace('MA1409','MA1413').replace('RawRepackProof','RawExactOwnership')
for a in ('"runtime"\n','"time"\n'):
 assert t.count(a)==1
 t=t.replace(a,'')
t=t.replace('defer ma1409RawProof.Store(false)','oldProof:=ingestAblate.fullVerify;defer func(){ingestAblate.fullVerify=oldProof}()')
t=t.replace('for pair := range 5 {','for pair := range 2 {')
i=t.index('ma1409FastCalls.Store(0)')
j=t.index('st, e := OpenStore(dir)',i)
t=t[:i]+'''ingestAblate.fullVerify = mode==0
        r,e:=repackStore(dir,repackOptions{TargetBytes:2<<20,MaxLivePercent:90,Compress:c.compress})
        mustOK(t,e)
        if r.PacksWritten==0 {t.Fatal("no real pack rewrite")}
        '''+t[j:]
i=t.index('t.Logf("MA1413 lane=')
j=t.index('\n',i)
t=t[:i]+'''t.Logf("MA1413 shape=%s full=%t pair=%d packs=%d",c.name,mode==0,pair,r.PacksWritten)'''+t[j:]
assert 'ma1409' not in t
(p/'src/ma1413_raw_repack_proof_test.go').write_text(t)
