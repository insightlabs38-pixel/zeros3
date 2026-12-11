from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1675/generate.py",str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) readVerifiedManifestAs(');b=s.index('// manifestCreatedAt is',a)
q=s[a:b]
o='err = json.Unmarshal(data, &man)'
assert q.count(o)==1
q=q.replace(o,'man, err = decodeLegacyManifestValue(data)')
helper='''// Keep the legacy generic JSON target separate: compact reads should not
// allocate a manifest just because this other branch passes one to Unmarshal.
func decodeLegacyManifestValue(data []byte) (manifestV1,error) {
	var m manifestV1
	err:=json.Unmarshal(data,&m)
	return m,err
}

'''
p.write_text(s[:a]+q+helper+s[b:])
