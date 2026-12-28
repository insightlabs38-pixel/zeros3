from pathlib import Path
import sys,difflib
s=Path(sys.argv[1]).read_text();a='''// apply takes one whole line, without its newline, at offset off.
func (s *consumeState) apply(off int64, line []byte) error {''';assert s.count(a)==1
b='''// consumeValueIn is consumeValue for an already fully validated JSON line.
func consumeValueIn(b []byte, path []string) (string, bool) {
\tv := streamJSONIn(b, path)
\tif v == nil { return "", false }
\treturn string(v), true
}

'''+a
p=s.replace(a,b);start=p.index(a);end=p.index('\n// put makes',start);part=p[start:end];assert part.count('consumeValue(line,')==4;part=part.replace('consumeValue(line,','consumeValueIn(line,');p=p[:start]+part+p[end:]
out=Path('/workspace/scratch/59970b1bf780/zs-2778-candidate.go');out.write_text(p)
import subprocess;subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(out)],check=True);r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',sys.argv[1],str(out)],capture_output=True);assert r.returncode==1;Path('studies/2778/native.patch').write_bytes(r.stdout)
