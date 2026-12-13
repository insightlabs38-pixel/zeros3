from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
out=['package main']
for t in ('syncChunkDescriptor','syncCommitRequest','nativeBatchEnvelope[T any]'):
    a=s.index(f'type {t} struct {{')
    b=s.index('\n}',a)+2
    out.append(s[a:b])
Path(sys.argv[2]).write_text('\n'.join(out)+'\n')
