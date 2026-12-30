"""Extract both actual DF135 decoders, sharing unchanged routines only.
This comparator uses the original native encoder and identical blocks."""
from pathlib import Path
import sys
base,trial,lab=[Path(p).read_text() for p in sys.argv[1:]]
def body(s,tag):
    a=s.index(tag)
    return s[a:s.index('\n}',a)+2]
def span(s):
    return s[s.index('const (\n\tscBits'):s.index('\n}',s.index('func scCopy('))+2]
print('''package main
import ("bytes";"crypto/sha256";"encoding/binary";"fmt";"math";"math/bits";"os";"runtime";"slices";"sync";"syscall";"time";"unsafe")''')
for tag in ['type pdHuffScratch struct','func pdHuffLens(']:
    assert body(base,tag)==body(trial,tag)
    print(body(base,tag))
a,b=map(span,(base,trial))
print(a)
assert a[:a.index('type scDecoder struct')]==b[:b.index('const scBatch =')]
assert a[a.index('var scDecoders'):a.index('func (d *scDecoder) lz(')]==b[b.index('var scDecoders'):b.index('func (d *scDecoder) lz(')]
assert body(a,'var scTokLong')==body(b,'var scTokLong')
print(b[b.index('const scBatch ='):b.index('var scDecoders')].replace('scDecoder','trialDecoder'))
for tag in ['func (d *scDecoder) arr(','func (d *scDecoder) lz(','func scCopy(','func scRepeats(','func scValues(']:
    changed=body(b,tag)
    for word in ['Decoder','Copy','Repeats','Values']:
        changed=changed.replace('sc'+word,'trial'+word)
    print(changed)
print(lab)
