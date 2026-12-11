from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
ret=(q/'ma1327/src/zeros3.go').read_text()
typed=(q/'ma1326/src/zeros3.go').read_text()
s=ret
def cut(s,a,b):
 i=s.index(a);return s[i:s.index(b,i)]
def swap(a,b):
 global s
 assert s.count(a)==1,a[:120]
 s=s.replace(a,b)
a='// parsePruneHistoryPayload validates'
b='// removeHistoryLocked'
swap(cut(ret,a,b),cut(typed,a,b))
a='// buildPruneFrames groups'
b='// applyPruneFrame resolves'
t=cut(typed,a,b)
memo=cut(ret,'\tdefer func() { // whether or not every frame applied','\tif len(res.Versions)')
p1=t.index('\tdefer func() { // whether or not every frame applied')
p2=t.index('\tif len(res.Versions)',p1)
t=t[:p1]+memo+t[p2:]
swap(cut(ret,a,b),t)
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1326/src/ma1326_test.go').read_text().replace('MA1326TypedFrameRestore','MA1330IntegratedRestore').replace('MA1326TypedFrameEquivalence','MA1330IntegratedFrameEquivalence')
a=t.index('\tdefer func() { // whether or not every frame applied')
b=t.index('\tif len(res.Versions)',a)
t=t[:a]+memo+t[b:]
(p/'src/ma1330_test.go').write_text(t)
