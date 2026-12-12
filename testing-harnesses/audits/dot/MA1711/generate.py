from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type reachOpts struct {');b=s.index('// maintMark is',a)
q=s[a:b]
assert q.count('obs  rootObserver')==1
s=s[:a]+q.replace('obs  rootObserver','obs  rootObserver\n\tbinaryObs func(rootScope,string,string,[32]byte,int64)')+s[b:]
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('// Stage 2: analyse',a)
q=s[a:b]
q=q.replace('if obs != nil','if obs != nil || o.binaryObs!=nil')
s=s[:a]+q+s[b:]
a=s.index('want := func(scope rootScope');b=s.index('mergeSteps := ',a)
q=s[a:b];o='tbl.put(sum, length)'
assert q.count(o)==1
s=s[:a]+q.replace(o,o+'\n\t\t\tif o.binaryObs!=nil{o.binaryObs(scope,bucket,key,sum,length)}')+s[b:]
o='type tierTargets struct{ want map[string]chunkWant }'
assert s.count(o)==1
s=s.replace(o,'''type tierTargets struct{
	want map[string]chunkWant
	binary map[[32]byte]chunkWant
}
func (tt *tierTargets) binaryObserve(rs tierResolver) func(rootScope,string,string,[32]byte,int64) {
	return func(scope rootScope,bucket,key string,sha [32]byte,_ int64){
		t:=rs.resolve(scope,bucket,key)
		w,ok:=tt.binary[sha]
		if !ok{w.t=t}
		w.t=min(w.t,t);w.mask|=1<<t
		tt.binary[sha]=w
	}
}''')
o='func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {'
assert s.count(o)==1
s=s.replace(o,o+'\n\tif tt.binary!=nil{w,ok:=tt.binary[sum];return w,ok}')
a=s.index('func (s *Store) scanLooseLive(');b=s.index('func (s *Store) summarizeTargets',a)
q=s[a:b]
head=q[:q.index('\n')+1]
q=head+'''	return s.scanLooseLiveBoundary(referenced,nil)
}
func (s *Store) scanLooseLiveBoundary(referenced map[string]bool,tbl *digestTable)(map[[32]byte]int64,error){
'''+q[len(head):]
q=q.replace('d.IsDir() || !referenced[d.Name()]','d.IsDir() || (tbl==nil && !referenced[d.Name()])').replace('if herr != nil {','if herr != nil || tbl!=nil && !tbl.has(sum) {')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) summarizeTargets(');b=s.index('// rebalance converges',a)
q=s[a:b]
q=q.replace('for sha, w := range tg.want {','report:=func(w chunkWant,length int64){').replace('rr.ChunkLength[sha]','length')
x=q.rfind('\n}')
q=q[:x]+'''
	if tg.binary!=nil{
		for k,w:=range tg.binary{
			ln:=int64(0)
			if i:=rr.tbl.find(k);i>=0{ln=rr.tbl.lens[i]}
			report(w,ln)
		}
	}else{
		for sha,w:=range tg.want{report(w,rr.ChunkLength[sha])}
	}
'''+q[x:]
s=s[:a]+q+s[b:]
o='loose, err := s.scanLooseLive(rr.ReferencedChunks)'
assert s.count(o)==1
s=s.replace(o,'''var rrTable *digestTable
	if tg.binary!=nil && !opt.Apply{rrTable=rr.tbl}
	loose,err:=s.scanLooseLiveBoundary(rr.ReferencedChunks,rrTable)''')
p.write_text(s)
