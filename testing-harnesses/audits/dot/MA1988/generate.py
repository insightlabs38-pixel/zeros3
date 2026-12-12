from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func checkBackupImage('); b=s.index('// ---- verify, list, release',a)
v=s[a:b]
v=v.replace('image := filepath.Join','var scratch []byte\n\timage := filepath.Join',1)
assert v.count('io.Copy(h, io.LimitReader(f, l.size+1))')==1
v=v.replace('h := sha256.New()','''h := sha256.New()
		// Match io.Copy's small LimitedReader buffer on tiny files while
		// retaining scratch across this sequential verification.
		need := int(min(l.size, (32<<10)-1)) + 1
		if cap(scratch) < need {
			scratch = make([]byte, 1<<bits.Len(uint(need-1)))
		}''',1)
v=v.replace('io.Copy(h, io.LimitReader(f, l.size+1))','io.CopyBuffer(h, io.LimitReader(f, l.size+1), scratch[:need])',1)
p.write_text(s[:a]+v+s[b:])
