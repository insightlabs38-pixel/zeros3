from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
old='''	for d := 0; d < arrayZstdDepth && c >= 0 && i-c <= m.mask && c < i; d++ {
		if binary.LittleEndian.Uint32(p[c:]) == want {
			if k := length(c); k > n+2 || n == 0 && k >= 4 {
				src, n = c, k
			}
		}'''
new='''	for d := 0; d < arrayZstdDepth && c >= 0 && i-c <= m.mask && c < i; d++ {
		// Later matches must improve a positive best by more than two.
		// Neither a longer chain nor a full prefix scan can change it
		// when the remaining limit is already within that margin.
		if n > 0 && limit <= n+2 {
			break
		}
		if binary.LittleEndian.Uint32(p[c:]) == want && (n == 0 || p[c+n+2] == p[i+n+2]) {
			if k := length(c); k > n+2 || n == 0 && k >= 4 {
				src, n = c, k
			}
		}'''
assert s.count(old)==1;s=s.replace(old,new,1)
# Exact incumbent oracle for whole frame, unchanged shared entropy functions.
enc=a[a.index('func arrayZstd(p []byte'):a.index('func arrayZstdBlock(')]
match=a[a.index('type arrayMatcher struct'):a.index('// ---- metadata',a.index('type arrayMatcher struct'))]
match=match.replace('const (\n\tarrayZstdHashBits = 16\n\tarrayZstdDepth    = 8\n)\n','')
enc=enc.replace('func arrayZstd(','func stockArrayZstd2093(').replace('newArrayMatcher(','stockNewArrayMatcher2093(')
match=match.replace('newArrayMatcher','stockNewArrayMatcher2093').replace('arrayMatcher','stockArrayMatcher2093')
(d/'stock_oracle_test.go').write_text('package main\nimport("bytes";"encoding/binary";"math/bits")\n'+enc+match)
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/"zeros3.go";q.write_text(s);subprocess.run(["gofmt","-w",str(q)],check=True)
 a=subprocess.run(["diff","-u","--label","a/zeros3.go","--label","b/zeros3.go",str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/"native.patch").write_bytes(a.stdout)
subprocess.run(["gofmt","-w",str(d/"stock_oracle_test.go")],check=True)
