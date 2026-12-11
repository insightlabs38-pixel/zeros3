from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) readVerifiedManifestAs('); b=s.index('// manifestCreatedAt is',a)
q=s[a:b]
o='''		err = json.Unmarshal(data, &man)'''
assert q.count(o)==1
alt=q.replace('readVerifiedManifestAs(', 'readVerifiedManifestLocal(',1).replace(o,'		man, err = decodeLegacyManifestValue(data)')
guard='''	if ma1676Decode {return s.readVerifiedManifestLocal(id,wantSHA,h,refs,text)}
'''
start=q.index('\n')+1
q=q[:start]+guard+q[start:]
s=s[:a]+'''var ma1676Decode bool

func decodeLegacyManifestValue(data []byte)(manifestV1,error){
	var man manifestV1
	err:=json.Unmarshal(data,&man)
	return man,err
}

'''+q+alt+s[b:]
p.write_text(s)
