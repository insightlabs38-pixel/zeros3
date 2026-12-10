from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1014/src/zeros3.go').read_text()
a=s.index('func profileCompiledAuthority(');b=s.index('func (s *Store) stageCompiledAuthority(',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('var frames []compiledAuthFrame','mode:=ma1021Mode.Load()\n var frames []compiledAuthFrame')
edit('seen := map[[32]byte]bool{id: true}','''var seen map[[32]byte]bool
 if mode&1==0{seen=map[[32]byte]bool{id:true}}''')
edit('''				if !seen[id] {
					seen[id] = true
					frame.components = append(frame.components, id)
				}''','''
                found:=false
                if seen==nil{found=slices.Contains(frame.components,id)}else{found=seen[id]}
                if !found{
                 frame.components=append(frame.components,id)
                 if seen!=nil{seen[id]=true}else if len(frame.components)>8{
                  seen=make(map[[32]byte]bool,len(frame.components))
                  for _,v:=range frame.components{seen[v]=true}
                 }
                }''')
edit('joined = append(joined, part...)','''if mode&2!=0&&joined==nil{joined=make([]byte,0,n)}
 joined=append(joined,part...)''')
edit('ends = p.sourceEnd','''ends=p.sourceEnd
 if mode&4!=0{
  frames=make([]compiledAuthFrame,0,p.frames)
  sources=make([][32]byte,0,len(ends))
 }''')
edit('ends, sources = p.index.sourceEnds, p.index.Sources','''ends,sources=p.index.sourceEnds,p.index.Sources
 if mode&4!=0{frames=make([]compiledAuthFrame,0,len(p.index.Frames))}''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
t=(p.parent/'ma1019/src/ma1019_test.go').read_text().replace('MA1019','MA1021')
t=t.replace('"runtime"','"runtime"\n "sync/atomic"')
t=t.replace('func TestMA1021FullCandidate','var ma1021Mode atomic.Int64\n\nfunc TestMA1021FullCandidate',1)
t=t.replace('[]int64{0,18,16}','[]int64{0,1,2,4,7,16}').replace('[]int64{0, 18, 16}','[]int64{0,1,2,4,7,16}')
t=t.replace('ma1009Mode.Store(arm)','ma1009Mode.Store(18)\n ma1021Mode.Store(arm)')
assert 'ma1021Mode.Store(arm)' in t and '0,1,2,4,7,16' in t
(p/'src'/'ma1021_test.go').write_text(t)
