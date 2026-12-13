from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
x='func uploadMissingSyncChunks(cfg syncClientConfig, plan syncPlan, missing map[string]bool) (uploadedBytes int64, err error) {'
a=s.index(x);b=s.index('\n// syncPrecondition',a)
f=s[a:b]
anchor='items := make([]transferWork, 0, len(plan.unique))'
assert f.count(anchor)==1
f=f.replace(anchor,'''var once sync.Once
	var shared *os.File
	var identity os.FileInfo
	defer func(){if shared!=nil{_ = shared.Close()}}()
	read:=func(off,n int64)([]byte,error){
		if ma2506Share && off>=0 && n>=0{
			once.Do(func(){
				f,err:=os.Open(cfg.LocalPath)
				if err!=nil{return}
				st,err:=f.Stat()
				if err!=nil{_ = f.Close();return}
				shared,identity=f,st
				ma2506SharedOpen.Add(1)
			})
			if shared!=nil{
				now,err:=os.Stat(cfg.LocalPath)
				if err==nil && os.SameFile(identity,now){
					out:=make([]byte,n)
					if _,err=shared.ReadAt(out,off);err==nil{
						ma2506Guarded.Add(1)
						return out,nil
					}
				}
			}
		}
		ma2506Reopen.Add(1)
		return readSyncFileRange(cfg.LocalPath,off,n)
	}
	'''+anchor)
old='readSyncFileRange(cfg.LocalPath, plan.offsetBySHA[d.SHA256], d.Length)'
assert f.count(old)==1
f=f.replace(old,'read(plan.offsetBySHA[d.SHA256], d.Length)')
p.write_text(s[:a]+'''var ma2506Share bool
var ma2506Reopen,ma2506Guarded,ma2506SharedOpen atomic.Uint64
'''+f+s[b:])
