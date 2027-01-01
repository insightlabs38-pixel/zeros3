"""Actual deflate Avro and original native V2 candidate selection portable subset.
Full native test remains queued; no native Parquet or Puffin decoding claim.
"""
from pathlib import Path
import subprocess,sys,hashlib
out=Path(sys.argv[1]);subprocess.run(['python','studies/5194/portable_avro_preflight.py',str(out)],check=True)
p=Path('owner251/zeros3.go');b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4';s=b.decode()
a=s.index('type (\n\ticeCount struct');z=s.index('type tableManifest struct',a);x=s[a:z];a=s.index('type tableDeleteIndex struct');z=s.index('// deleteIndex reads the manifests',a);x+=s[a:z];a=s.index('func (ix *tableDeleteIndex) apply(');z=s.index('// TableInfo is what',a);x+=s[a:z];(out/'delete_index.go').write_text('package main\nimport("cmp";"encoding/binary";"slices";"strings")\nconst tableDelPath=2147483546\n'+x)
t=Path('studies/5201/reference_test.go').read_text();old='''	if _, e := parseTableMetadata(b); e == nil {
		t.Fatal("V2 widened")
	}''';assert t.count(old)==1;t=t.replace(old,'// Full owner V2 version gate checked only in the full native test.');t+='\ntype legacyData5199 struct{f tableFile;rid *int64}\n';(out/'dv_test.go').write_text(t)
