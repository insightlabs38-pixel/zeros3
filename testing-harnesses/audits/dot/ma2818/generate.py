from pathlib import Path
import subprocess
import sys
owner, pack, tail_generator, output=map(Path,sys.argv[1:])
a=owner.read_text()
b=pack.read_text()
start="func (b *packBuilder) Finish("
end="// Abort closes and removes an unfinished staging file"
i,j=a.index(start),a.index(end)
x,y=b.index(start),b.index(end)
replacement=b[x:y]
assert "packFinishIndexRows" in replacement and "writeIndexSlabs" in replacement
buf=output.with_suffix(".intermediate.go")
buf.write_text(a[:i]+replacement+a[j:])
subprocess.run([sys.executable, str(tail_generator), str(buf), str(output)],check=True)
