from pathlib import Path
import sys, hashlib
base=Path(sys.argv[1])
patch=Path('studies/3546/out/candidate.patch').read_text().splitlines(keepends=True)
hunks=[i for i,l in enumerate(patch)if l.startswith('@@')]
assert len(hunks)==2 and patch[hunks[-1]].startswith('@@ -342172,3 +342172,444 @@')
suffix=''.join(l[1:]for l in patch[hunks[-1]+1:] if l.startswith('+') and not l.startswith('+++'))
assert suffix.startswith('\n// NARView') and suffix.count('func OpenNAR(')==1
rawpatch=Path('studies/3546/native.patch').read_text().splitlines(keepends=True)
rawsuffix=''.join(l[1:]for l in rawpatch if l.startswith('+')and not l.startswith('+++'))
assert suffix==rawsuffix
s=base.read_text()
assert 'func OpenNAR(' not in s and 'func (n NixNarInfo) VerifyNixContentAddressPath()' in s
base.write_text(s+suffix)
print('exact NAR accepted final appended declarations',len(suffix.encode()),hashlib.sha256(suffix.encode()).hexdigest())
