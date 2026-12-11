from pathlib import Path
import subprocess,sys,re
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1702/generate.py",str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) appendHistoryReachSteps(');b=s.index('func (s *Store) reachabilityScanOpts',a)
q=s[a:b]
o=q.index('\tconst block=512')
q=q[:o]+q[o:].replace('var blocks [][]reachStep','var blocks [][]reachStep\n\tvar small [32]reachStep',1)
o='''			if n%block==0 {blocks=append(blocks,make([]reachStep,block))}
			blocks[len(blocks)-1][n%block]=reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256}
			n++'''
n='''			step:=reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256}
			if ma1703Adaptive && n<len(small){
				small[n]=step
			}else{
				if ma1703Adaptive && n==len(small){
					b:=make([]reachStep,block)
					copy(b,small[:])
					blocks=append(blocks,b)
				}else if n%block==0 {blocks=append(blocks,make([]reachStep,block))}
				blocks[len(blocks)-1][n%block]=step
			}
			n++'''
assert q.count(o)==1
q=q.replace(o,n)
q=q.replace('if n==0{return steps,nil}','if n==0{return steps,nil}\n\tif ma1703Adaptive && n<=len(small){return append(steps,small[:n]...),nil}')
p.write_text(s[:a]+'var ma1703Adaptive bool\n\n'+q+s[b:])
