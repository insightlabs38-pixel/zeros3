from pathlib import Path
import re,sys
source,inc,out=sys.argv[1:]
s=Path(source).read_text()
extra=Path(inc).read_text()
extra=re.sub(r'\n\s*wide \[\]uint64', '',extra)
extra=extra.replace('func repDXnewReplayDirectory(p *repIXPrefixIndex, streamBytes int, mode string)', 'func repDXnewReplayDirectory(p *repIXPrefixIndex, streamBytes int)')
extra=extra.replace('mode=="base" || mode=="radix" || ', '')
extra=extra.replace('mode=="rank" && ', '')
old='''	if mode=="wide" {
		d.wide=make([]uint64,m)
	} else {
		d.thin=make([]uint32,m)
		d.tagged=n<=65535
	}'''
assert old in extra
extra=extra.replace(old,'''	d.thin=make([]uint32,m)
	d.tagged=n<=65535''')
old='''			if d.wide!=nil {
				if d.wide[pos]==0 {d.wide[pos]=uint64(key)<<32|uint64(i+1);break}
			}else if d.thin[pos]==0 {'''
assert old in extra
extra=extra.replace(old,'''			if d.thin[pos]==0 {''')
start=extra.index('} else if d.wide!=nil {')
end=extra.index('} else if d.thin!=nil {',start)
extra=extra[:start]+extra[end:]
extra=extra.replace('if k<2 || k>4 || n<512','// Avoid setup for tiny or heavily colliding dictionaries, and bound memory.\n\tif k<2 || k>4 || n<512')
extra=extra.replace('if k==2 {\n\t\td.presence', 'if k==2 {\n\t\t// The full two-byte domain fits in an 8 KiB exact bitmap.\n\t\td.presence')
extra=extra.replace('for attempts:=0;attempts<16;attempts++ {\n\t\t\tif d.thin[pos]==0','// Bound placement; any unplaced entry remains available through p.Get.\n\t\tfor attempts:=0;attempts<16;attempts++ {\n\t\t\tif d.thin[pos]==0')
a=s.index('func repDXDecodeFrom(');z=s.index('\n// Port source',a)
fn=s[a:z]
old='''pi[sp] = repIXNewPrefixIndex(tb.ID[sp], repDXspaceK0(k0, auto, len(tb.ID[sp])))
		b := sr[repDXspaceOf(sp)]'''
assert fn.count(old)==1
fn=fn.replace(old,'''pi[sp] = repDXreplayRadixPrefix(tb.ID[sp], repDXspaceK0(k0, auto, len(tb.ID[sp])))
		b := sr[repDXspaceOf(sp)]
		dir := repDXnewReplayDirectory(pi[sp],len(b))''')
assert fn.count('pi[sp].Get(b)')==1
fn=fn.replace('pi[sp].Get(b)','dir.get(b)')
Path(out).write_text(s[:a]+extra+'\n'+fn+s[z:])
