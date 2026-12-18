"""Fuse format validation passes without changing path or inventory acceptance."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);mode=sys.argv[2];s=p.read_text()
if mode in ('path','both'):
 i=s.index('func backupPathOK(')
 j=s.index('// backupPathLess',i)
 s=s[:i]+'''func backupPathOK(p string) bool {
	if len(p)==0 || len(p)>4096 || p[0]=='/' {return false}
	start:=0
	for i:=0;i<len(p);i++ {
		c:=p[i]
		if c<=' ' || c>'~' || c=='\\\\' {return false}
		if c=='/' {
			if i==start || p[start:i]=="." || p[start:i]==".." {return false}
			start=i+1
		}
	}
	return start<len(p) && p[start:]!="." && p[start:]!=".."
}

'''+s[j:]
if mode in ('fields','both'):
 i=s.index('func readBackupInventory(')
 j=s.index('// imageRemoteInventory',i)
 t=s[i:j]
 a='''		size, perr := strconv.ParseInt(string(sz), 10, 64)
		l.dir = bytes.Equal(a, []byte("dir"))
		canonical := len(sz) > 0 && sz[0] >= '0' && sz[0] <= '9' && (len(sz) == 1 || sz[0] != '0')
		if !ok1 || !ok2 || !l.dir && !isLowerHex(string(a), 64) || l.dir && !bytes.Equal(sz, []byte("0")) || perr != nil || !canonical || !backupPathOK(p) {'''
 b='''		size, validSize := parseBackupInventorySize(sz)
		l.dir = bytes.Equal(a, []byte("dir"))
		if !ok1 || !ok2 || !validSize || (l.dir && size != 0) || (!l.dir && !parseBackupInventoryDigest(a, &l.sum)) || !backupPathOK(p) {'''
 assert t.count(a)==1
 t=t.replace(a,b)
 a='''		if !l.dir {
			hex.Decode(l.sum[:], a)
		}
'''
 assert t.count(a)==1
 t=t.replace(a,'')
 s=s[:i]+t+'''func parseBackupInventorySize(s []byte) (int64,bool) {
	if len(s)==0 || len(s)>19 || len(s)>1 && s[0]=='0' {return 0,false}
	// At most 19 decimal digits fit in uint64. Check signed range once.
	var v uint64
	for _, c:=range s {
		d:=c-'0'
		if d>9 {return 0,false}
		v=v*10+uint64(d)
	}
	return int64(v),v<=1<<63-1
}

var backupInventoryNibbles = func()[256]byte {
	var t [256]byte
	for i:=range t {t[i]=255}
	for c:=byte('0');c<='9';c++ {t[c]=c-'0'}
	for c:=byte('a');c<='f';c++ {t[c]=c-'a'+10}
	return t
}()

func parseBackupInventoryDigest(s []byte,dst *[32]byte) bool {
	if len(s)!=64 {return false}
	for i:=range dst {
		a,b:=backupInventoryNibbles[s[i*2]],backupInventoryNibbles[s[i*2+1]]
		if a|b==255 {return false}
		dst[i]=a<<4|b
	}
	return true
}

'''+s[j:]
p.write_text(s)
