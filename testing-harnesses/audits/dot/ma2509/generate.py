from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def extract(start):
 a=s.index(start);return s[a:s.index('\n}',a)+3]
pieces=[extract("type "+n) for n in ("syncChunkDescriptor struct","syncCommitRequest struct","nativeBatchEnvelope[T any] struct")]
Path(sys.argv[2]).write_text("package main\n\n"+"\n".join(pieces))
