from pathlib import Path
import sys,subprocess
a,b,c=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'lr872/build-test.py'),str(a),str(p/'lr872/test-body.in'),str(c)],check=True)
s=c.read_text().replace('func TestLR872ActualCacheTrace','func TestLR873RealCacheBlocks')
s=s.replace(' "compress/gzip"',' "compress/gzip"\n "compress/flate"\n "encoding/binary"\n "encoding/hex"\n "hash/crc32"\n "syscall"')
s=s.replace(' l.exact("three physical release scopes")',' l.exact("three physical release scopes")\n lr873Check(t,l.dir)')
c.write_text(s+b.read_text())
