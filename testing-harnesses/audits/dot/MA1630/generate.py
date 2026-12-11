from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (store *Store) gcOffline(')
b=s.index('\nfunc ',a+1)
r=s[a:b]
for name in ('Chunk','Manifest'):
 old='unreachable{0}Paths = append(unreachable{0}Paths, path)'.format(name)
 assert r.count(old)==1
 r=r.replace(old,'if apply || ma1630Legacy { '+old+' }')
needle='\tif !apply {\n\t\treturn res, nil'
assert r.count(needle)==1
r=r.replace(needle,'''	if ma1630RetentionProbe != nil {
		ma1630RetentionProbe(unreachableChunkPaths, unreachableManifestPaths)
	}
'''+needle)
s=s[:a]+'''// Test-only switches; a production patch needs just if apply.
var ma1630Legacy bool
var ma1630RetentionProbe func([]string,[]string)

'''+r+s[b:];p.write_text(s)
