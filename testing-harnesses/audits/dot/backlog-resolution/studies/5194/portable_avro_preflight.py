"""Extract exact owner Avro metadata primitives for actual all-deflate fixture preflight.
Native full owner build is separately queued; no stub may claim V2 version-gate or Parquet/DV decode.
"""
from pathlib import Path
import hashlib,sys
p=Path('owner251/zeros3.go');b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4';s=b.decode();dest=Path(sys.argv[1]);dest.mkdir(exist_ok=True,parents=True)
a=s.index('var (\n\terrBerg ');z=s.index('// ---- what Iceberg\'s files say',a);part=s[a:z];i=part.index('\tcase "snappy": // a CRC-32');j=part.index('\tdefault:',i);part=part[:i]+part[j:] # all 99 actual Avro files independently checked as deflate; other codecs explicitly fall to stock refusal
x=s.index('func readAllLimited(');y=s.index('\n// readBufferedBody',x);part+=s[x:y]
x=s.index('func bergList(');y=s.index('\n// bergEntries',x);part+='\ntype bergManifest struct{path string;size,spec int64;deletes bool}\n'+s[x:y]
head='package main\nimport("bytes";"cmp";"compress/flate";"encoding/binary";"encoding/json";"errors";"fmt";"io";"maps";"math";"slices")\nconst bergBlockMax=256<<20\n'
(dest/'avro.go').write_text(head+part)
t=Path('studies/5194/reference_test.go').read_text();t=t[:t.index('type legacyData5199')].replace('\n\t"encoding/binary"','');t=t.replace('\n\tt.Run("legacy-delete-5199", TestNativeInheritedLegacyDeletes5199)','').replace('\n\tt.Run("dv-precedence-5201", TestNativeDVPrecedence5201)','');old='''		if _, e := parseTableMetadata(b); e == nil {
			t.Fatal("ordinary V2 reader widened without qualification")
		}''';assert t.count(old)==1;t=t.replace(old,'// Full owner V2 gate checked only in full native reference.')
(dest/'reference_test.go').write_text(t)
