from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1695/generate.py",str(p)],check=True)
s=p.read_text()
o='func (s *Store) ma1692AppendHistory(steps []reachStep) ([]reachStep,error){'
assert s.count(o)==1
s=s.replace(o,'''var ma1699Blocks bool

func (s *Store) ma1699BlockedHistory(steps []reachStep)([]reachStep,error){
	s.mu.Lock()
	v,release,err:=s.nsHistoryView("")
	s.mu.Unlock()
	if err!=nil{return nil,err}
	defer release()
	const block=512
	var blocks [][]reachStep
	n:=0
	for v.next(){
		list,err:=v.value()
		if err!=nil{return nil,s.nsFailed(err)}
		bucket,key,_:=strings.Cut(string(v.key),"\\x00")
		for _,e:=range list{
			if n%block==0 {blocks=append(blocks,make([]reachStep,block))}
			blocks[len(blocks)-1][n%block]=reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256}
			n++
		}
	}
	if err:=s.nsFailed(v.err);err!=nil{return nil,err}
	if n==0{return steps,nil}
	out:=make([]reachStep,len(steps)+n)
	off:=copy(out,steps)
	for _,b:=range blocks{off+=copy(out[off:],b)}
	return out,nil
}

'''+o+'''
	if ma1699Blocks {return s.ma1699BlockedHistory(steps)}''')
p.write_text(s)
