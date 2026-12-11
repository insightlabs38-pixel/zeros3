from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1285/src/zeros3.go').read_text().replace('ma1285','ma1292')
for i in range(3):
 a='ma1292Times[%d] = time.Since(ma1292Start).Nanoseconds()'%i
 assert s.count(a)==1
 s=s.replace(a,a+'\n ma1292Mark(%d)'%i)
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1287/src/ma1287_test.go').read_text().replace('ma1287','ma1292').replace('MA1287','MA1292').replace('VerifiedStorageReads','SnapshotSidecarStorageReads')
a='''expected := q.PackBytes * 2
						single := strings.HasPrefix(lane.name, "single-")
						if single && mode == 1 {
							expected = q.PackBytes
						}'''
assert t.count(a)==1
t=t.replace(a,'expected:=q.PackBytes')
(p/'src/ma1292_test.go').write_text(t)
