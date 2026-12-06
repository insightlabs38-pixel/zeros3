from pathlib import Path
import sys
source, inc, out, mode = sys.argv[1:5]
s=Path(source).read_text()
a=s.index('func repDXDecodeFrom(');z=s.index('\n// Port source',a)
p=s[a:z]
query='pi[sp].Get(b)'
assert p.count(query)==1
if mode!='base':
 needle='\n\t\tb := sr[repDXspaceOf(sp)]'
 assert p.count(needle)==1
 v='mode' if mode=='matrix' else '"'+mode+'"'
 p=p.replace(needle,needle+'\n\t\tmode := '+('lr61Mode' if mode=='matrix' else v))
 orig='pi[sp] = repIXNewPrefixIndex(tb.ID[sp], repDXspaceK0(k0, auto, len(tb.ID[sp])))'
 assert p.count(orig)==1
 p=p.replace(orig,'k := repDXspaceK0(k0, auto, len(tb.ID[sp]))')
 p=p.replace(needle,needle+'''
		mode := '''+('lr61Mode' if mode=='matrix' else v)+'''
		if mode == "radix" || mode == "rank" {
			pi[sp] = repDXreplayRadixPrefix(tb.ID[sp], k)
		} else {
			pi[sp] = repIXNewPrefixIndex(tb.ID[sp], k)
		}
		dir := repDXnewReplayDirectory(pi[sp],len(b),mode)''',1)
 # Remove the pre-insertion mode line after dir.
 p=p.replace('dir := repDXnewReplayDirectory(pi[sp],len(b),mode)\n\t\tmode := '+('lr61Mode' if mode=='matrix' else v),'dir := repDXnewReplayDirectory(pi[sp],len(b),mode)')
 p=p.replace(query,'dir.get(b)')
 extra=Path(inc).read_text()
 if mode=='matrix':extra+='\nvar lr61Mode = "base" // research-only selector\n'
 s=s[:a]+extra+'\n'+p+s[z:]
Path(out).write_text(s)
