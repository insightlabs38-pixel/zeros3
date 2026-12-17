from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func checkBackupImage(')
z=s.index('\n// ---- verify, list, release',i)
f=s[i:z]
a0='	image := filepath.Join(artifact, backupImageDir)'
assert f.count(a0)==1
f=f.replace(a0,a0+'''
	var scratch []byte
	h := sha256.New()
	var sum [32]byte''')
old='''		h := sha256.New()
		if _, err := io.Copy(h, io.LimitReader(f, l.size+1)); err != nil {
			return err
		}
		if !bytes.Equal(h.Sum(nil), l.sum[:]) {'''
new='''		h.Reset()
		if scratch == nil {
			scratch = make([]byte, 32<<10)
		}
		if _, err := io.CopyBuffer(h, io.LimitReader(f, l.size+1), scratch); err != nil {
			return err
		}
		if !bytes.Equal(h.Sum(sum[:0]), l.sum[:]) {'''
assert f.count(old)==1
b.write_text(s[:i]+f.replace(old,new)+s[z:])
