from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2273/generate.py',str(p)],check=True)
s=p.read_text()
old='''	if opt.GC {
		if files, err = s.maintDeadFiles(ep, &rr, live, opt.MaxDeletes); err != nil {
			return rep, err
		}
	}'''
assert s.count(old)==1
s=s.replace(old,''' if opt.GC {
  start:=time.Now()
  if ma2280Candidate.Load(){files,err=s.ma2273CandidateDeadFiles(ep,&rr,live,opt.MaxDeletes)}else{files,err=s.maintDeadFiles(ep,&rr,live,opt.MaxDeletes)}
  ma2280EnumerationNS.Add(time.Since(start).Nanoseconds())
  ma2280Enumerated.Add(int64(len(files)))
  if err!=nil{return rep,err}
 }''')
mark='// maintainPass is one pass under maintMu.'
assert s.count(mark)==1
p.write_text(s.replace(mark,'''var ma2280Candidate atomic.Bool
var ma2280EnumerationNS,ma2280Enumerated atomic.Int64
'''+mark))
