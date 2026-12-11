from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (s *Store) tierStatus(')
b=s.index('\n}',a)+2
orig=s[a:b]
f=orig.replace('s.scanChunkFiles(rr.ReferencedChunks)','walkFileBytes(filepath.Join(s.root, "chunks"), func(string) bool { return false })')
f=f.replace('s.packUsages(rr.live())','s.packUsagesLive(rr.liveSet())')
assert f!=orig
s=s[:a]+f+s[b:]
a=s.index('if args[0] == "status" {\n\t\tstore, err := OpenStoreSharedPrefix',s.index('func printTierStatusHuman'))
e=s.index('\n\topt := tierMoveOptions',a)
f=s[a:e]
assert f.count('store.computeReachability(false)')==1
s=s[:a]+f.replace('store.computeReachability(false)','store.reachabilityScan(false,nil)',1)+s[e:]
(p/'src/zeros3.go').write_text(s)
testpath=p/'src/ma1180_test.go'
testpath.write_text(testpath.read_text()+'\n'+orig.replace('func (s *Store) tierStatus(','func (s *Store) ma1180LegacyTierStatus(',1)+'\n')
