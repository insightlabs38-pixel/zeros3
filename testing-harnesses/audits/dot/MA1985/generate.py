from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func backupPathOK('); b=s.index('// backupPathLess',a)
val=s[a:b].replace('func backupPathOK(', 'func ma1985PathOK(').replace('for _, c := range strings.Split(p, "/") {','for c := range strings.SplitSeq(p, "/") {')
assert val!=s[a:b]
a=s.index('func readBackupInventory('); b=s.index('// imageRemoteInventory',a)
v=s[a:b].replace('func readBackupInventory(name string, fn func(backupInventoryLine) error)','func ma1985Read(name string, fn func(backupInventoryLine) error, lean bool)')
x=v.index('		s := string(');y=v.index('		if prev != ""',x)
base=v[x:y]
assert 'strconv.FormatInt' in base
v=v[:x]+'''    var l backupInventoryLine
    var size int64
    var p string
    if lean {
     a, rest, ok1 := bytes.Cut(line[:len(line)-1], []byte(" "))
     sz, path, ok2 := bytes.Cut(rest, []byte(" "))
     p = string(path)
     l.dir = len(a) == 3 && string(a) == "dir"
     var perr error
     size, perr = strconv.ParseInt(string(sz), 10, 64)
     if !ok1 || !ok2 || !l.dir && !isLowerHex(string(a), 64) ||
        l.dir && string(sz) != "0" || perr != nil || size < 0 ||
        len(sz) == 0 || sz[0] < '0' || sz[0] > '9' || len(sz) > 1 && sz[0] == '0' ||
        !ma1985PathOK(p) {
      return zero, 0, fmt.Errorf("backup inventory: line %d is malformed", n+2)
     }
     if !l.dir { hex.Decode(l.sum[:],a) }
    } else {
    '''+base.replace('var l backupInventoryLine','').replace('sz, p, ok2 := strings.Cut(rest, " ")','sz, path, ok2 := strings.Cut(rest, " ")\n p=path').replace('size, perr := strconv.ParseInt(sz, 10, 64)','var perr error\n size, perr = strconv.ParseInt(sz, 10, 64)')+'''
    if !l.dir { hex.Decode(l.sum[:], []byte(a)) }
    }
'''+v[y:]
old='''		if !l.dir {
			hex.Decode(l.sum[:], []byte(a))
		}
'''
assert v.count(old)==1
v=v.replace(old,'',1)
p.write_text(s[:b]+val+v+s[b:])
