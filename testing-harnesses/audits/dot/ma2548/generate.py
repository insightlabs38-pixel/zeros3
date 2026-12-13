from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (s *Store) verifyWholeObjects(')
b=s.index('// verifyWholeReuseBudget',a)
x=s[a:b]
old='''	bad := make([]bool, rr.tbl.len())
	for _, i := range rr.invalidChunks {
		bad[i] = true
	}'''
assert x.count(old)==1
x=x.replace(old,'''	bad := makeWholeProofInvalid(rr.tbl.len(), rr.invalidChunks)''')
assert x.count('bad []bool')==1 and x.count('bad[idx]')==1
x=x.replace('bad []bool','bad wholeProofInvalid').replace('bad[idx]','bad.has(idx)')
helper='''type wholeProofInvalid []uint64

func makeWholeProofInvalid(n int, invalid []uint32) wholeProofInvalid {
	if len(invalid) == 0 {
		return nil
	}
	bits := make(wholeProofInvalid, (n-1)/64+1)
	for _, i := range invalid {
		if int64(i) >= int64(n) {
			panic("invalid whole proof digest index")
		}
		bits[i>>6] |= uint64(1) << uint(i&63)
	}
	return bits
}

func (bad wholeProofInvalid) has(i int) bool {
	return len(bad) != 0 && bad[i>>6]&(uint64(1)<<uint(i&63)) != 0
}

'''
# Keep the existing verifyWholeObjects documentation attached to its method.
insert=s.index('// verifyWholeObjects feeds every live manifest')
q.write_text(s[:insert]+helper+s[insert:a]+x+s[b:])
