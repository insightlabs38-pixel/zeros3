import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('type ReplicaProof struct');b=s.index('const replicaRecordFormat',a);c=s.index('func (r *replicaRecord) write(');z=s.index('// about keeps',c);e=s.index('func syncDir(');f=s.index('// newSectionReader',e);g=s.index('func writeBundleAtomic(');h=s.index('// ---- streaming parser',g);i=s.index('type BundleStats struct');j=s.index('\n}',i)+2
(d/'stock.go').write_text('package main\nimport("bufio";"encoding/json";"io";"os";"path/filepath";"time")\n'+s[a:b]+s[c:z]+s[e:f]+s[i:j]+'\n'+s[g:h])
