from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:])
raw=p.read_bytes()
assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()=="9ad1f5781e42094dc7573beacee8df0a469fac7a"
s=raw.decode()
a=s.index("func (s *Store) rootGroupCut")
b=s.index("\n}\n",a)+3
q.write_text("""package main
type Store struct{txn bool}
func(s *Store)txnOn()bool{return s.txn}
type segRecord struct{data []byte}
type rootCommitReq struct{seg []segRecord;lead chan struct{}}
var txnGroupMaxBytes int
"""+s[a:b])
