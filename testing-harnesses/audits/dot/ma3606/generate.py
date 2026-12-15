from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3594/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) ma3590CompletionSnapshot(');j=s.index('\n// CompleteMultipartUpload',i)
v=s[i:j]
def rep(old,new):
    global v
    assert v.count(old)==1,old
    v=v.replace(old,new)
rep('parts=make([]*multipartPart,len(requested))\n\tthreshold','threshold')
rep('len(parts)>=threshold','len(requested)>=threshold')
rep('first:=0\n\tif detached {','''first:=0
	delayed:=detached && ma3606DelayAlloc.Load()
	var checked [32]*multipartPart
	if !delayed {parts=make([]*multipartPart,len(requested))}
	if detached {''')
rep('first=min(len(parts),int(ma3594Preflight.Load()))', '''first=min(len(requested),int(ma3594Preflight.Load()))
		if delayed && first>len(checked) {panic("ma3606: unsupported experiment preflight")}''')
rep('parts[i]=mp\n\t\t}\n\t\tfor i:=first;i<len(parts);i++', '''if delayed {checked[i]=mp} else {parts[i]=mp}
		}
		if delayed {
			parts=make([]*multipartPart,len(requested))
			copy(parts,checked[:first])
		}
		for i:=first;i<len(parts);i++''')
b.write_text(s[:i]+'var ma3606DelayAlloc atomic.Bool\n\n'+v+s[j:])
