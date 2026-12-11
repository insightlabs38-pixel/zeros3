from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1687/generate.py",str(p)],check=True)
s=p.read_text()
s=s.replace('var ma1687Trial bool\n\n','')
s=s.replace('if ma1687Trial{w.h.listRecordScratch=&w.raw;w.h.listDecodeScratch=&w.decoded}','w.h.listRecordScratch=&w.raw;w.h.listDecodeScratch=&w.decoded')
assert 'ma1687Trial' not in s
# These are loans to synchronous consumers, not a feature exclusive to LIST.
s=s.replace('listRecordScratch','recordScratch').replace('listDecodeScratch','decodedScratch').replace('takeListRecordScratch','takeRecordScratch')
s=s.replace('// A LIST owns this buffer and never grows it beyond the record reuse limit.', '// A synchronous borrower owns this buffer and caps its retained capacity.')
p.write_text(s)
