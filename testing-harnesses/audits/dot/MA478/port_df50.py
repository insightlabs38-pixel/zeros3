#!/usr/bin/env python3
"""Deterministically resolve the closed DF50 plus final DF49 audit overlay."""
from pathlib import Path
import hashlib, re, subprocess, sys

EXPECTED = (
    'de677b0eb3ea112c526a63a288ee86aa685d7e11dc23f75464d1dd9a1f3d72b9',
    '125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f',
    '0b883fbdf38b60e9d0c49a673e9d303e61026d74556301138a97e7655cb75ab6',
)
def run():
    current, base, audit, out = [Path(p) for p in sys.argv[1:]]
    for want, path in zip(EXPECTED,(current,base,audit)):
        if hashlib.sha256(path.read_bytes()).hexdigest()!=want:
            raise SystemExit(f'input does not match pinned {want}')
    m=subprocess.run(['git','merge-file','--diff3','-p','-L','DF50_CLOSED','-L','DF49_BASE',
                      '-L','DF49_AUDIT',str(current),str(base),str(audit)],capture_output=True,text=True)
    if m.returncode!=6:raise SystemExit(f'expected exactly six conflicts: {m.returncode} {m.stderr}')
    decisions=[]
    def resolve(part):
        up, before, ours=part.groups()
        if 'sh.flights' in up and 'ManifestUUID' in before:
            assert '&& !refuse' in up and 'sh.flights[sha] == f' in ours
            decisions.append('manifest: retain both flight identity and DF50 retired gate')
            src='\t\t\tdelete(sh.flights, sha)\n'
            assert up.count(src)==1
            return up.replace(src,'\t\t\tif sh.flights[sha] == f {\n'+src+'\t\t\t}\n')
        if 'c.retired.has(tag)' in up and 'epoch != c.epoch.Load()' in ours:
            decisions.append('verified chunks: keep retired digest and early epoch gates')
            return up+ours
        if up.startswith('// purge drops'):
            decisions.append('program comment: preserve callers-only prior-flight contract')
            return ours
        if 'delete(c.flight, k)' in up and 'c.admit(k, p, tag, agen)' in up:
            assert 'if c.flight[k] == fl' in ours and 'p != nil && gen != c.gen' in up
            decisions.append('program: retain flight identity, read/flight generation and DF50 tag admission')
            return up.replace('\tdelete(c.flight, k)\n',
                '\tif c.flight[k] == fl {\n\t\tdelete(c.flight, k)\n\t}\n').replace(
                'p != nil && gen != c.gen','p != nil && (gen != c.gen || fl.gen != c.gen)')
        if re.fullmatch(r"(?:\t'[A-Z]': \"[0-9a-f]{64}\",\n)+",up):
            decisions.append('producer table: placeholder pending exact toolchain regeneration')
            return up
        raise SystemExit('unexpected pinned conflict')
    p=re.compile(r'^<<<<<<< DF50_CLOSED\n(.*?)^\|{7} DF49_BASE\n(.*?)^=======\n(.*?)^>>>>>>> DF49_AUDIT\n',re.S|re.M)
    merged,n=p.subn(resolve,m.stdout)
    if n!=6 or re.search(r'^(<<<<<<<|>>>>>>>|=======|\|{7}) ',merged,re.M):
        raise SystemExit('unresolved merge')
    # The two branches added the same cache-wide generation to different
    # parts of the struct, so git did not mark it as a textual conflict.
    start=merged.index('type xdProgCache struct {')
    end=merged.index('\n}',start)
    block=merged[start:end]
    duplicate='\n\tgen        uint64'
    assert block.count(duplicate)==1 and '\n\tgen  uint64 // DF50' in block
    merged=merged[:start]+block.replace(duplicate,'')+merged[end:]
    decisions.append('program cache struct: one cache-wide generation, keep the upstream field and comment')
    out.write_text(merged)
    for x in decisions:print(x)
    print(hashlib.sha256(out.read_bytes()).hexdigest())
if __name__=='__main__':run()
