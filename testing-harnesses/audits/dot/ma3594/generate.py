from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3590/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) ma3590CompletionSnapshot(');j=s.index('\n// CompleteMultipartUpload',i)
v=s[i:j]
a=v.index('\tif detached {');q=v.index('\n\tfor i,p:=range parts{',a)
v=v[:a]+'''	check:=func(rp completedPart,mp *multipartPart)error{
		if mp==nil {return fmt.Errorf("%w: part %d was never uploaded", errInvalidPart, rp.PartNumber)}
		wantETag:=strings.Trim(rp.ETag,`"`)
		if wantETag=="" || !strings.EqualFold(wantETag,mp.etag) {
			return fmt.Errorf("%w: part %d etag does not match the uploaded part",errInvalidPart,rp.PartNumber)
		}
		return nil
	}
	first:=0
	if detached {
		first=min(len(parts),int(ma3594Preflight.Load()))
		for i,rp:=range requested[:first] {
			mp:=up.parts[rp.PartNumber]
			if err:=check(rp,mp);err!=nil{return nil,"",nil,err}
			parts[i]=mp
		}
		for i:=first;i<len(parts);i++ {parts[i]=up.parts[requested[i].PartNumber]}
		release()
	}
	for i:=first;i<len(parts);i++ {
		rp:=requested[i]
		mp:=parts[i]
		if !detached {mp=up.parts[rp.PartNumber]}
		if err:=check(rp,mp);err!=nil{return nil,"",nil,err}
		parts[i]=mp
	}
'''+v[q:]
b.write_text(s[:i]+'var ma3594Preflight atomic.Uint32\n\n'+v+s[j:])
