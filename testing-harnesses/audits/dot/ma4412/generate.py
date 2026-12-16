from pathlib import Path
import sys
p,chk=map(Path,sys.argv[1:]);s=p.read_text()
k='if a.refold {\n\t\t\ta.foldOrdinal(sha, want)\n\t\t}'
assert s.count(k)==1
s=s.replace(k,'''if a.refold {
			// A short chain's stock scratch map fits on the stack.
			// Bound bitmap clearing to at most one KiB of marks per refold.
			if a.depth[sha]>=2 && len(a.closure)<=8192 {
				a.foldOrdinal(sha,want)
			}else{
				a.fold(sha,want,map[[32]byte]bool{})
			}
		}''')
s=s.replace('if words > 16384 {','if words > 128 {')
p.write_text(s)
t=chk.read_text()
t=t.replace('TestMA4404BoundedWideAuthority','TestMA4412CleanWideAuthority').replace('MA4404','MA4412')
t=t.replace('"runtime"','')
i=t.index('\tfor round := range 6 {')
j=t.index('\n\tserved :=',i)
t=t[:i]+'''	for range 4 {
		tg:=&tierTargets{want:map[string]chunkWant{}}
		rr,e:=s.computeReachabilityObserved(false,tg.observer(rs));ok4394(t,e)
		if !rr.OK()||rr.AuthManifests!=384||!reflect.DeepEqual(oracle,tg.want){t.Fatal("wide projection differs",rr.OK(),rr.AuthManifests,len(tg.want),len(oracle))}
	}
'''+t[j:]
t+='''

func TestMA4412RefoldGuard(t *testing.T) {
 for _,x:=range []struct{n,depth int; scratch bool}{{1024,1,false},{1024,2,true},{8192,4,true},{8193,4,false}}{
   a:=&authReachCtx{refold:true,closure:make(map[[32]byte]authFold,x.n),visited:map[[32]byte]bool{},depth:map[[32]byte]int{}}
   keys:=make([][32]byte,x.n)
   for i:=range x.n{keys[i]=sha256.Sum256([]byte(fmt.Sprint(i)));a.closure[keys[i]]=authFold{ord:i}}
   root:=keys[0]
   a.visited[root]=true;a.depth[root]=x.depth
   a.closure[root]=authFold{ord:0,own:[]chunkRef{{Length:6}},bases:[]xdBaseRef{{SHA:keys[x.n-1]},{SHA:keys[x.n-1]}}}
   a.closure[keys[x.n-1]]=authFold{ord:x.n-1,own:[]chunkRef{{Length:4}}}
   for range 3{
    var got []int64
    d,e:=a.mark(root,func(p []chunkRef){got=append(got,p[0].Length)},nil,1)
    if e!=nil||d!=x.depth||!reflect.DeepEqual(got,[]int64{4,6})||(len(a.refoldBits)>0)!=x.scratch||len(a.refoldBits)>128{
      t.Fatal("bounded refold changed",x,d,e,got,len(a.refoldBits))
    }
   }
 }
}
'''
chk.write_text(t)
