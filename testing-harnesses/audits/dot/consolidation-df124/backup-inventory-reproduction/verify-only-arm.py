"""Verification-only inventory pass: bounded path scratch, same validation."""
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
i=s.index('func backupPathOK(')
j=s.index('// backupPathLess',i)
s=s[:i]+'''func backupPathOK(p string) bool { return inventoryPathOK(p) }

func inventoryPathOK[P ~string | ~[]byte](p P) bool {
	if len(p)==0 || len(p)>4096 || p[0]=='/' {return false}
	validComp:=func(a,b int)bool {
		if a==b{return false}
		if p[a]!='.'{return true}
		return b-a>2 || b-a==2 && p[a+1]!='.'
	}
	start:=0
	for i:=0;i<len(p);i++ {
		c:=p[i]
		if c<=' ' || c>'~' || c=='\\\\' {return false}
		if c=='/' {
			if !validComp(start,i) {return false}
			start=i+1
		}
	}
	return validComp(start,len(p))
}

func inventoryPathCompare(a,b []byte) int {
	for {
		ai,bi:=bytes.IndexByte(a,'/'),bytes.IndexByte(b,'/')
		ac,bc:=a,b
		if ai>=0 {ac=a[:ai]}
		if bi>=0 {bc=b[:bi]}
		if diff:=bytes.Compare(ac,bc);diff!=0{return diff}
		if ai<0 || bi<0 {
			if ai<0 && bi<0 {return 0}
			if ai<0 {return -1}
			return 1
		}
		a,b=a[ai+1:],b[bi+1:]
	}
}

'''+s[j:]
i=s.index('func readBackupInventory(')
j=s.index('func parseBackupInventorySize',i)
t=s[i:j]
for a,b in [
 ('prev := ""','prev := ""\n\tvar prevRaw [4096]byte\n\tvar prevLen int'),
 ('\n\t\tp := string(path) // neither the digest nor the decimal field may outlive the buffer',''),
 ('!backupPathOK(p)','!inventoryPathOK(path)'),
 ('''		if prev != "" && backupPathCompare(prev, p) >= 0 {''','''		if fn == nil {
			if prevLen != 0 && inventoryPathCompare(prevRaw[:prevLen],path)>=0 {
				return zero, 0, fmt.Errorf("backup inventory: line %d is out of order or repeated", n+2)
			}
			prevLen = copy(prevRaw[:],path)
			continue
		}
		p := string(path)
		if prev != "" && backupPathCompare(prev, p) >= 0 {'''),
]:
 assert t.count(a)==1,a
 t=t.replace(a,b)
s=s[:i]+t+s[j:]
noop='func(backupInventoryLine) error { return nil })'
assert s.count(noop)==4
p.write_text(s.replace(noop,'nil)'))
