from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();old='func pqDecodeFlat(r io.ReaderAt, f *repPQFile, c *repPQChunk) (*pqFlat, error) {'
assert s.count(old)==1
p.write_text(s.replace(old,Path(__file__).with_name('implementation.go.txt').read_text()+old.replace('pqDecodeFlat','pqDecodeFlatUncached'),1))
