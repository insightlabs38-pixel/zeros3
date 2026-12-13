from pathlib import Path
import re,sys
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
m=re.search(r'(?m)^func normalizedSyncDigest\(.*?^\}',s,re.S|re.M)
old=m[0]
tail='return sum, hex.EncodeToString(sum[:]), nil'
assert old.count(tail)==1
new=old.replace(tail,'''var canonical [64]byte
	hex.Encode(canonical[:], sum[:])
	if bytes.Equal([]byte(hexDigest), canonical[:]) {
		return sum, hexDigest, nil
	}
	return sum, string(canonical[:]), nil''')
q.write_text(s[:m.start()]+new+s[m.end():])
t.write_text('package main\nimport("encoding/hex";"fmt")\n'+old.replace('func normalizedSyncDigest(', 'func ma2542Stock(',1)+'\n')
