from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func checkBackupImage('); b=s.index('// ---- verify, list, release',a)
v=s[a:b].replace('func checkBackupImage(artifact string, fn func(backupInventoryLine)) error {','func ma1986Verify(artifact string, fn func(backupInventoryLine)) error {')
v=v.replace('image := filepath.Join','var scratch []byte\n\timage := filepath.Join',1)
assert v.count('io.Copy(h, io.LimitReader(f, l.size+1))')==1
v=v.replace('h := sha256.New()','''h := sha256.New()
		need := int(min(l.size, (32<<10)-1)) + 1
		if cap(scratch) < need {
			scratch = make([]byte, 1<<bits.Len(uint(need-1)))
		}''',1)
v=v.replace('io.Copy(h, io.LimitReader(f, l.size+1))','io.CopyBuffer(h, io.LimitReader(f, l.size+1), scratch)',1)
p.write_text(s[:b]+v+s[b:])
