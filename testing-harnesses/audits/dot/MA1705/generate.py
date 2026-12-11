from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1702/generate.py",str(p)],check=True)
s=p.read_text()
o='''	defer release()
	const block=512'''
n='''	defer release()
	const block=512
	if ma1705Guarded {
		remaining:=0
		if v.base.t!=nil{remaining=v.base.t.dir.Rows}
		for _,l:=range v.layers{
			for _,b:=range l.blocks{remaining-=len(b)}
		}
		if remaining<block{
			old,err:=s.collectHistory(v)
			if err!=nil{return nil,err}
			for _,o:=range old{
				e:=o.entry
				steps=append(steps,reachStep{kind:stepManifest,scope:scopeHistory,bucket:o.bucket,key:o.key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256})
			}
			return steps,nil
		}
	}'''
assert s.count(o)==1
s=s.replace(o,n).replace('var ma1702Blocks bool','var ma1702Blocks bool\nvar ma1705Guarded bool')
p.write_text(s)
