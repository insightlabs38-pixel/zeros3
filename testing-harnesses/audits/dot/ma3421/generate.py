from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3417/generate.py'),str(a),str(b)],check=True)
s=b.read_text();i=s.index('var ma3417StackHex atomic.Bool')
j=s.index('// matches reports',i)
s=s[:i]+'''// sameCanonicalSHAHex matches the original exact lowercase text,
 // without allocating a temporary canonical string.
func sameCanonicalSHAHex(sum [32]byte,text string) bool{
    var scratch [2*sha256.Size]byte
    hex.Encode(scratch[:],sum[:])
    return string(scratch[:])==text
}

'''+s[j:]
s=s.replace('ma3417IdentityMatches','sameCanonicalSHAHex')
assert 'ma3417' not in s
b.write_text(s)
