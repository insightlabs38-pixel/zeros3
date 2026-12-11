from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
t=(p.parent/'ma1301/src/ma1301_test.go').read_text().replace('ma1301','ma1303').replace('MA1301SharedDryRunMark','MA1303SharedDryRunUsage')
t=t.replace('"bytes"','"bytes"\n "cmp"\n "errors"\n "slices"')
a='ma1303CollectReadOnly(rr reachabilityResult)'
assert t.count(a)==1
t=t.replace(a,'ma1303CollectReadOnly(rr reachabilityResult, inventory []packUsage)')
a='usages := store.packUsagesLive(live)'
assert t.count(a)==1
t=t.replace(a,'usages:=inventory\n if usages==nil{usages=store.packUsagesLive(live)}')
i=base.index('func (s *Store) repack(rr reachabilityResult, opt repackOptions)')
j=base.index('if !rr.deletionSafe() {',i)
r=base[i:j]
r=r.replace('repack(rr reachabilityResult, opt repackOptions)','ma1303DryRepack(rr reachabilityResult, opt repackOptions, us []packUsage)')
r=r.replace('defer s.purgeServingCaches()','if !opt.DryRun{return RepackResult{},errors.New("diagnostic dry run only")}\n defer s.purgeServingCaches()')
r=r.replace('us := s.packUsagesLive(live)','if us==nil{us=s.packUsagesLive(live)}')
r+='return res,errors.New("unexpected non-dry stage")\n}\n'
i=t.index('func TestMA1303SharedDryRunUsage(')
t=t[:i]+r+'\n'+t[i:]
t=t.replace('arm := range 2','arm := range 3').replace('(pair + arm) % 2','(pair + arm) % 3')
a='rep, err = s.repack(rr, opt)'
assert t.count(a)==1
t=t.replace(a,'''if mode==2 {
   rep,err=s.ma1303DryRepack(rr,opt,inventory)
 }else {
   rep,err=s.repack(rr,opt)
 }''')
a='var rr reachabilityResult'
assert t.count(a)==1
t=t.replace(a,a+'\n var inventory []packUsage')
a='gc, err = s.ma1303CollectReadOnly(rr)'
assert t.count(a)==1
t=t.replace(a,'''if mode==2{inventory=s.packUsagesLive(rr.liveSet())}
 gc, err = s.ma1303CollectReadOnly(rr,inventory)''')
t=t.replace('{"loose", "packed-pruned", "mixed"}','{"loose", "packed-pruned", "mixed", "many-packs"}')
t=t.replace('n := 80','n := 80; if lane=="many-packs"{n=320}')
t=t.replace('c, e := compactStore(root, compactOptions{Tier: tierCold, TargetBytes: 512 << 10, MinBytes: 1, PackSmall: true})','size:=int64(512<<10);if lane=="many-packs"{size=8<<10};c, e := compactStore(root, compactOptions{Tier: tierCold, TargetBytes: size, MinBytes: 1, PackSmall: true})')
t=t.replace('if lane != "loose" && rep.PackCount == 0 {','if lane=="many-packs" && rep.PackCount<4 {t.Fatal("multi-pack control not exercised",rep.PackCount)}; if lane != "loose" && rep.PackCount == 0 {')
assert 'TargetBytes: size' in t and 'multi-pack control' in t
(p/'src/ma1303_test.go').write_text(t)
