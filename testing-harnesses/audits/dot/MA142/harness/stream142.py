#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='''type packHandles struct {
	st   *packState
	pack int32
	f    *packFile
}'''
assert s.count(old)==1
s=s.replace(old,old[:-2]+"\n\tlooseProof []byte\n}")
a=s.index("func (s *Store) copyAtTierH("); b=s.index("\n// replacePacksTo",a)
part=s[a:b]
old='''if data, err := os.ReadFile(s.chunkPath(sum)); err == nil && sha256.Sum256(data) == sum {'''
assert part.count(old)==1
part=part.replace(old,'''if looseProof142(s.chunkPath(sum), sum, h) {''')
s=s[:a]+part+'''
// looseProof142 verifies an already-named local copy without materializing
// its body. The private worker scratch is lazy and reused across hot proofs.
func looseProof142(path string, sum [32]byte, owner *packHandles) bool {
	f,err:=os.Open(path)
	if err!=nil{return false}
	defer f.Close()
	var fixed [4096]byte
	buf:=fixed[:]
	if owner!=nil {
		if owner.looseProof==nil {owner.looseProof=make([]byte,32<<10)}
		buf=owner.looseProof
	}
	digest:=sha256.New()
	for {
		n,e:=f.Read(buf)
		if n>0 {digest.Write(buf[:n])}
		if e==io.EOF {
			var observed [32]byte
			digest.Sum(observed[:0])
			return observed==sum
		}
		if e!=nil || n==0 {return false}
	}
}
'''+s[b:]
Path(sys.argv[2]).write_text(s)
