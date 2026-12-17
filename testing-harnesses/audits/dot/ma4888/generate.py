from pathlib import Path
import subprocess,sys,tempfile

a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4888-describe-size-") as t:
    tmp=Path(t)/"test.go"
    prior=Path(__file__).resolve().parent.parent/"ma4880/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(tmp)],check=True)
    s=tmp.read_text()
key="n += len(first) + 64 + len(middle) + len(strconv.AppendInt(digits[:0], sm.length(i), 10)) + 1"
assert s.count(key)==1
s=s.replace(key,"""d:=0
		if fastSizing {d=descriptorDigitsMA4888(sm.length(i))} else {d=len(strconv.AppendInt(digits[:0],sm.length(i),10))}
		n += len(first) + 64 + len(middle) + d + 1""")
key="n := len(prefix) + len(\"[]}\") + sm.chunkCount() - 1"
assert s.count(key)==1
s=s.replace(key,key+"""
	fastSizing:=digitSizingMA4888.Load()
	if fastSizing {digitSizingWritesMA4888.Add(1)}""")
s+="""

var digitSizingMA4888 atomic.Bool
var digitSizingWritesMA4888 atomic.Int64
var decimalThresholdMA4888 = [...]uint64{1,10,100,1000,10000,100000,1000000,10000000,100000000,1000000000,10000000000,
100000000000,1000000000000,10000000000000,100000000000000,1000000000000000,10000000000000000,
100000000000000000,1000000000000000000,10000000000000000000}

func descriptorDigitsMA4888(n int64) int {
	u := uint64(n)
	k := (bits.Len64(u)*1233)>>12
	if k>0 && u<decimalThresholdMA4888[k] {k--}
	return k+1
}
"""
assert '"math/bits"' in s
b.write_text(s)
