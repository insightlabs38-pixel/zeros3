from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='c6317f4abacfed766782500b29789913bf1ebf07'
s=b.decode()
a=s.index('func vqEffort(');z=s.index('\n// vqMeasure',a);fn=s[a:z].strip()
a=s.index('type VectorRecall struct');z=s.index('\nvar vqSettle',a);decl=s[a:z].strip()
a=s.index('type VectorQuery struct');z=s.index('\n// VectorFound',a);request=s[a:z].strip()
# Preserve full exact request declaration, provide only inert related types.
base='package main\nimport ("cmp";"encoding/json";"fmt")\ntype RecordsAt struct{}\ntype VectorMetric string\ntype QueryExpr struct{}\n'+request+'\n'+decl+'\n'+fn+'\n'
assert fn.count('x.K >= min(k, x.K)')==1 and fn.count('x.K >= k')==1
variant=fn.replace('func vqEffort(','func sameK5162(').replace('x.K >= min(k, x.K)','x.K == k').replace('x.K >= k','x.K == k')
Path(sys.argv[2]).write_text(base+variant+'\n')
print('exact source function SHA256',hashlib.sha256(fn.encode()).hexdigest())
