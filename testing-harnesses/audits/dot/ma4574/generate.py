from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func readBackupInventory(')
z=s.index('\n// imageRemoteInventory',i)
f=s[i:z]
old='''		s := string(line[:len(line)-1])
		a, rest, ok1 := strings.Cut(s, " ")
		sz, p, ok2 := strings.Cut(rest, " ")
		var l backupInventoryLine
		size, perr := strconv.ParseInt(sz, 10, 64)
		l.dir = a == "dir"
		if !ok1 || !ok2 || !l.dir && !isLowerHex(a, 64) || l.dir && sz != "0" || perr != nil || size < 0 || sz != strconv.FormatInt(size, 10) || !backupPathOK(p) {'''
new='''		a, rest, ok1 := bytes.Cut(line[:len(line)-1], []byte(" "))
		sz, path, ok2 := bytes.Cut(rest, []byte(" "))
		p := string(path) // neither the digest nor the decimal field may outlive the buffer
		var l backupInventoryLine
		size, perr := strconv.ParseInt(string(sz), 10, 64)
		l.dir = bytes.Equal(a, []byte("dir"))
		canonical := len(sz) > 0 && sz[0] >= '0' && sz[0] <= '9' && (len(sz) == 1 || sz[0] != '0')
		if !ok1 || !ok2 || !l.dir && !isLowerHex(string(a), 64) || l.dir && !bytes.Equal(sz, []byte("0")) || perr != nil || !canonical || !backupPathOK(p) {'''
assert f.count(old)==1
f=f.replace(old,new)
assert f.count('hex.Decode(l.sum[:], []byte(a))')==1
f=f.replace('hex.Decode(l.sum[:], []byte(a))','hex.Decode(l.sum[:], a)')
b.write_text(s[:i]+f+s[z:])
