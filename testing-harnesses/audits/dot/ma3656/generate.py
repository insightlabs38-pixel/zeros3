from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3626/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
old='if dec.More() || len(p.Entries) == 0 {'
assert s.count(old)==1
s=s.replace(old,'if dec.More() {',1)
i=s.index('func parsePruneHistoryPayload(')
j=s.index('\n// removeHistoryLocked',i)
v=s[i:j]
p='\tfor _, e := range p.Entries {'
assert v.count(p)==1
v=v.replace(p,'''	return p, ma3656ValidatePruneEntries(p)
}

func ma3656ValidatePruneEntries(p journalPruneHistoryPayload)error{
	if len(p.Entries)==0{return errors.New("prune-history: trailing data or no entries")}
	for _, e := range p.Entries {''')
k=v.index('func ma3656ValidatePruneEntries(')
v=v[:k]+v[k:].replace('return p, errors.New(','return errors.New(').replace('return p, fmt.Errorf(','return fmt.Errorf(').replace('return p, nil','return nil')
s=s[:i]+v+s[j:]
i=s.index('func ma3626ReusePruneFrames(');j=s.index('// ApplyHistoryPrune',i)
v=s[i:j]
assert v.count('emit func([]byte)error')==v.count('err:=emit(data)')==1
v=v.replace('ma3626ReusePruneFrames','ma3656ReuseTypedFrames',1).replace('emit func([]byte)error','emit func(journalPruneHistoryPayload,[]byte)error',1).replace('err:=emit(data)','err:=emit(cur,data)',1)
helper='''func ma3656AcceptTyped(p journalPruneHistoryPayload,data []byte) (journalPruneHistoryPayload,error){
	for _,e:=range p.Entries {
		if !utf8.ValidString(e.Bucket)||!utf8.ValidString(e.Key){return parsePruneHistoryPayload(data)}
		for _,id:=range e.VersionIDs {if !utf8.ValidString(id){return parsePruneHistoryPayload(data)}}
	}
	return p,ma3656ValidatePruneEntries(p)
}

'''
b.write_text(s[:j]+v+helper+s[j:])
