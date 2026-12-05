from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
w=' live: map[[32]byte]bool{}, depth: map[[32]byte]int{},'
assert s.count(w)==1
Path(sys.argv[2]).write_text(s.replace(w,''))
