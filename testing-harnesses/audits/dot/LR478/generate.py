from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr477/src/zeros3.go').read_text()
a='var lr477Projected atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr478ReuseRanks atomic.Bool')
a='manTbl        *digestTable'
i=s.index(a);j=s.index('\n',i)
s=s[:j]+'\n lr478CurrentCount int'+s[j:]
a='type liveSet struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n lr478CurrentCount int')
a='return &liveSet{chunks: r.tbl, manifests: r.manTbl}'
assert s.count(a)==1
s=s.replace(a,'return &liveSet{chunks:r.tbl,manifests:r.manTbl,lr478CurrentCount:r.lr478CurrentCount}')
a='res.manTbl = newDigestTable(len(res.ManifestSHA))'
assert s.count(a)==1
s=s.replace(a,a+'''
 if lr478ReuseRanks.Load()&&o.mark==nil&&!deep{
   // This is the verified, key-ordered prefix of roots already walked by
   // the offline mark. The existing digest table keys become ordinal slots.
   for _,st:=range steps{
     if st.kind!=stepManifest||st.scope!=scopeCurrent||st.jr{continue}
     if verified,ok:=res.ManifestSHA[st.uuid];ok&&verified==st.sha{
       res.manTbl.put(st.sha,0)
     }
   }
   res.lr478CurrentCount=res.manTbl.len()
 }''')
a='lr473Ranks map[[32]byte]uint32'
assert s.count(a)==1
s=s.replace(a,a+'\n lr478Rank func([32]byte)uint32')
a='''if lr477Projected.Load() {
       ranks=make(map[[32]byte]uint32)'''
assert s.count(a)==1
s=s.replace(a,'''if lr478ReuseRanks.Load() && live.lr478CurrentCount>0 {
       comp.lr478Rank=func(sum [32]byte)uint32{
          r:=live.manifests.find(sum)
          if r>=0&&r<live.lr478CurrentCount{return uint32(r)+1}
          return 0
       }
     }else if lr477Projected.Load() {
       ranks=make(map[[32]byte]uint32)''')
a='comp.lr473Ranks,comp.lr473Manifest=ranks,live.hasManifest'
assert s.count(a)==1
s=s.replace(a,a+'\n if comp.lr478Rank==nil{comp.lr478Rank=func(sum [32]byte)uint32{return ranks[sum]}}')
s=s.replace('comp.lr473Ranks[c.sum]', 'comp.lr478Rank(c.sum)').replace('comp.lr473Ranks[a.sum]', 'comp.lr478Rank(a.sum)').replace('comp.lr473Ranks[b.sum]', 'comp.lr478Rank(b.sum)')
(p/'src/zeros3.go').write_text(s)
t=(q/'lr477/src/lr477_rank_stage_test.go').read_text().replace('LR477','LR478')
t=t.replace('defer lr477Projected.Store(false)','lr477Projected.Store(true)\n defer lr477Projected.Store(false)\n defer lr478ReuseRanks.Store(false)')
t=t.replace('lr477Projected.Store(projected)','lr478ReuseRanks.Store(projected)')
t=t.replace('dt := time.Since(start)','dt:=time.Since(start)\n lr478ReuseRanks.Store(false)')
t=t.replace('projected=%t','reuse=%t')
assert 'lr478ReuseRanks.Store(projected)' in t
(p/'src/lr478_rank_stage_test.go').write_text(t)
