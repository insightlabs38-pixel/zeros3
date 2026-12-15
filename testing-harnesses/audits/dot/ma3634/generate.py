from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3626/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) applyHistoryPrune(');j=s.index('// nsPublishNow',i)
v=s[i:j]
old='''	frames, err := buildPruneFrames(res.Versions, frameTarget)
	if err != nil {
		return err
	}'''
assert v.count(old)==1
v=v.replace(old,'''	reuse:=ma3634ReuseFrames.Load()
	var frames [][]byte
	if !reuse {
		var err error
		frames,err=buildPruneFrames(res.Versions,frameTarget)
		if err!=nil {return err}
	}''',1)
a=v.index('\tfor _, payload := range frames {')
q=v.index('\n\tres.Applied = true',a)
consume=v[a:q].replace('for _, payload := range frames {','consume:=func(payload []byte)error{',1)
assert consume.rstrip().endswith('}')
consume=consume.rstrip()[:-1]+'''	return nil
	}
	if reuse {
		if err:=ma3626ReusePruneFrames(res.Versions,frameTarget,true,consume);err!=nil{return err}
	}else {
		for _,p:=range frames {if err:=consume(p);err!=nil{return err}}
	}'''
b.write_text(s[:i]+'var ma3634ReuseFrames atomic.Bool\n\n'+v[:a]+consume+v[q:]+s[j:])
