from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:])
raw=p.read_bytes()
assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()=="9ad1f5781e42094dc7573beacee8df0a469fac7a"
s=raw.decode()
a=s.index("const remoteCohortKeys =")
b=s.index("func remoteCohort(",a)
end=s.index("\n}\n",b)+3
anchor=s[a:end].replace("func remoteCohort(","func stockCohort(",1)
def variant(limit):
    m=s[b:end].replace("func remoteCohort(",f"func bounded{limit}(",1)
    m=m.replace('case ignore:\n\t\treturn ""','case ignore:\n\t\treturn ""\n\tcase len(roots)==0:\n\t\treturn "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"',1)
    o="\tfor _, r := range slices.Sorted(maps.Keys(roots)) {"
    if limit==64:
        n="var local [64]string\n\tkeys:=local[:0]\n\tfor r:=range roots{keys=append(keys,r)}\n\tslices.Sort(keys)\n\tfor _,r:=range keys{"
    else:
        n="var local [8]string\n\tvar keys []string\n\tif len(roots)<=len(local){keys=local[:0];for r:=range roots{keys=append(keys,r)};slices.Sort(keys)} else{keys=slices.Sorted(maps.Keys(roots))}\n\tfor _,r:=range keys{"
    assert m.count(o)==1
    m=m.replace(o,"\t"+n)
    m=m.replace("return hex.EncodeToString(h.Sum(nil))","var sum [32]byte\n\treturn hex.EncodeToString(h.Sum(sum[:0]))")
    return m
digest_only=s[b:end].replace("func remoteCohort(","func digestCohort(",1).replace("return hex.EncodeToString(h.Sum(nil))","var sum [32]byte\n\treturn hex.EncodeToString(h.Sum(sum[:0]))")
q.write_text('package main\nimport("crypto/sha256";"encoding/hex";"maps";"slices")\n'+anchor+'\n'+digest_only+'\n'+variant(8)+'\n'+variant(64)+'\n')
