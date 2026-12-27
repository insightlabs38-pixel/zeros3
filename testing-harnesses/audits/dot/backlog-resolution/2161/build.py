from pathlib import Path
import hashlib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func datasetCatalog(');b=s.index('// datasetCuts lists',a);f=s[a:b]
helper='''// datasetWrappedPrefix recognizes only the unescaped first refs key,
// or the usual version 0/1 followed by refs. The ordinary struct decoder
// still validates every byte and handles all duplicate/alias fields.
// Other key orders and plain catalogs keep their existing map parse.
func datasetWrappedPrefix(b []byte) bool {
 b=bytes.TrimSpace(b)
 if len(b)==0||b[0]!='{'{return false}
 b=bytes.TrimSpace(b[1:])
 key:=func(b []byte,k string)([]byte,bool){
  q,ok:=bytes.CutPrefix(b,[]byte(k))
  if !ok{return nil,false}
  q=bytes.TrimSpace(q)
  if len(q)==0||q[0]!=':'{return nil,false}
  return bytes.TrimSpace(q[1:]),true
 }
 if _,ok:=key(b,\x60"refs"\x60);ok{return true}
 q,ok:=key(b,\x60"version"\x60)
 if !ok||len(q)==0||q[0]!='0'&&q[0]!='1'{return false}
 q=bytes.TrimSpace(q[1:])
 if len(q)==0||q[0]!=','{return false}
 _,ok=key(bytes.TrimSpace(q[1:]),\x60"refs"\x60)
 return ok
}

'''
old='''raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	if raw["refs"] != nil {'''
new='''raw := map[string]json.RawMessage{}
    wrapped:=datasetWrappedPrefix(b)
    if !wrapped{
        if err:=json.Unmarshal(b,&raw);err!=nil{return nil,fmt.Errorf("catalog: %w",err)}
    }
    if wrapped||raw["refs"]!=nil{'''
assert f.count(old)==1;doc='// datasetCatalog reads a kerchunk reference file, version 1 or the plain map of version 0. The entries come sorted by key.\n'
assert s[:a].endswith(doc)
t=s[:a-len(doc)]+helper+doc+f.replace(old,new,1)+s[b:]
d=Path(__file__).parent;(d/'candidate.go').write_text(t);(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/json";"encoding/base64";"fmt";"errors";"strings";"slices")\n'+f.replace('func datasetCatalog(', 'func stockDatasetCatalog2161(',1))
