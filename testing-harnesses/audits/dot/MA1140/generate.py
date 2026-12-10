from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent/'ma1138'
s=(q/'src/zeros3.go').read_text()
prepare='''		if root.ObjSize == man.TotalLength && hex.EncodeToString(root.ObjSHA[:]) == man.ObjectSHA256 {
			ma1138Prepare(s, root)
		}
'''
assert s.count(prepare)==1
s=s.replace(prepare,'',1)
a=s.index('func ma1138Prepare(');b=s.index('\n}',a)+2
s=s[:a]+'''// Compact only a manifest-cache entry, and only after its ordinary range
// open has established the eligible wrapper. Existing readers retain their
// immutable descriptors; replacing the pointer does not touch FIFO or charge.
func (c *repReadCache) ma1140Promote(r *repRoot, rep *repObject) bool {
 if rep.Kind!=repKindConcat||rep.Size!=r.ObjSize{return false}
 for _,m:=range rep.Members{if m.Role!=repStored{return false}}
 // Bound the clone done under the shared cache lock. Larger roots
 // keep the unmodified dense path in this experiment.
 if len(r.Descs)>16{return false}
 points:=0
 for _,d:=range r.Descs{
  if len(d.Refs)<128||len(d.offs)!=len(d.Refs)+1{continue}
  points+=(len(d.Refs)+ma1138Stride-1)/ma1138Stride
  if points>4096{return false}
 }
 if points==0{return false}
 c.mu.Lock()
 defer c.mu.Unlock()
 entry,ok:=c.roots[r.ManifestUUID]
 if !ok||entry.root!=r{return false}
 copyRoot:=*r
 copyRoot.Descs=make(map[[32]byte]*repDesc,len(r.Descs))
 for id,d:=range r.Descs{
  if len(d.Refs)<128||len(d.offs)!=len(d.Refs)+1{copyRoot.Descs[id]=d;continue}
  x:=*d
  x.offs=make([]int64,(len(d.Refs)+ma1138Stride-1)/ma1138Stride)
  for i:=range x.offs{x.offs[i]=d.offs[i*ma1138Stride]}
  copyRoot.Descs[id]=&x
 }
 entry.root=&copyRoot
 c.roots[r.ManifestUUID]=entry
 return true
}'''+s[b:]
for old,new in [
 ('return s.repOpenRootReader(root, rng)','return s.repOpenRootReaderMode(root, rng, true)'),
 ('func (s *Store) repOpenRootReader(root *repRoot, rng byteRange) (objectReader, error) {','''func (s *Store) repOpenRootReader(root *repRoot, rng byteRange) (objectReader, error) {
 return s.repOpenRootReaderMode(root,rng,false)
}
func (s *Store) repOpenRootReaderMode(root *repRoot, rng byteRange, manifestRoot bool) (objectReader, error) {'''),
 ('src, root, rng, nil)','src, root, rng, nil, manifestRoot && source == src)'),
 ('src, rec.Root, rng, ctx.close)','src, rec.Root, rng, ctx.close, false)'),
 ('root *repRoot, rng byteRange, done func())','root *repRoot, rng byteRange, done func(), manifestRoot bool)'),
 ('produce = winRangeReader(wc, call, rng.start, rng.end-rng.start+1) // B9: decoded-window cache\n\t\t}', 'produce = winRangeReader(wc, call, rng.start, rng.end-rng.start+1) // B9: decoded-window cache\n\t\t}\n if manifestRoot{s.repCache().ma1140Promote(root,call.Rep)}')]:
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
base=(p.parent/'recovery-df67/src/zeros3.go').read_text()
start='// BEGIN rgProducerSource';end='// END rgProducerSource'
ix=s.index(start); jx=s.index(end,ix)
s=s[:ix]+base[base.index(start):base.index(end)]+s[jx:]
(p/'src/zeros3.go').write_text(s)
t=(q/'src/ma1138_test.go').read_text().replace('ma1138','ma1140').replace('MA1138','MA1140')
anchor='for i, x := range bank {'
assert t.count(anchor)==1
t=t.replace(anchor,anchor+'''
 if b:=read(x.key,0,0);!bytes.Equal(b,x.data){t.Fatal("cold signed whole",i)}
''',1)
anchor='fi, e := os.Stat(l.s.repRootPath(x.uuid))'
assert t.count(anchor)==1
t=t.replace(anchor,'''if b:=read(x.key,0,0);!bytes.Equal(b,x.data){t.Fatal("warm signed whole",i)}
 '''+anchor,1)
t=t.replace("signed=144 packs=", "signed_ranges=144 signed_whole=6 packs=")
(p/'src/ma1140_test.go').write_text(t+(p/'guard.go.txt').read_text())
