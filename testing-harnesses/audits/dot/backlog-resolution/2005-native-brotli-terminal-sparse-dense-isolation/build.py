from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text();o=s
def section(a,b):
 global s
 i=s.index(a);j=s.index(b,i);return s[i:j]
store=section('func (h *hcBrotliz3_hasher) store(data []byte, ix int) {','func hcBrotliz3_matchLen')
store=store.replace('*hcBrotliz3_hasher','*hcBrotliz3_terminalHasher',1).replace('off := uint32(h.num[key])&h.blockMask + key<<h.blockBits','index := uint32(h.num[key])&h.blockMask').replace('h.buckets[off] = uint32(ix)','h.setSlot(key,index,uint32(ix),h.row(key))')
match=section('func (h *hcBrotliz3_hasher) findLongestMatch(', '// searchStaticDictionary is SearchInStaticDictionary')
match=match.replace('*hcBrotliz3_hasher','*hcBrotliz3_terminalHasher',1).replace('bucket := h.buckets[key<<h.blockBits : (key+1)<<h.blockBits]','bucket := h.row(key)').replace('bucket[uint32(h.num[key])&h.blockMask] = uint32(cur)','h.setSlot(key,uint32(h.num[key])&h.blockMask,uint32(cur),bucket)')
back=section('func (e *hcBrotliz3_encoder) createBackwardReferences(numBytes, position int) {','type hcBrotliz3_bitWriter struct')
back=back.replace('createBackwardReferences(numBytes, position int)','createTerminalBackwardReferences(h *hcBrotliz3_terminalHasher,numBytes,position int)',1).replace('h, data, dc := e.h, e.rb.buf, &e.distCache','data, dc := e.rb.buf, &e.distCache',1)
a='func hcBrotliz3_matchLen(data []byte, a, b int, limit int) int {'
o=o.replace(a,(d/'sparse-core.txt').read_text()+'\n'+store+'\n'+match+'\n'+back+'\n'+a,1)
a='\tif e.h == nil {\n\t\te.h = hcBrotliz3_newHasher(e.quality, e.lgwin, int(e.hint), int(e.rb.mask), e.legacy, hcBrotliz3_theDict.Load())\n\t}\n\t// InitOrStitchToPreviousBlock'
assert o.count(a)==1
o=o.replace(a,'\tif e.h==nil && isLast && bytes>0 && bytes<=64<<10 && pos==0 && len(e.cmds)==0 && e.quality>=8 {\n h:=hcBrotliz3_newTerminalHasher(e.quality,e.lgwin,int(e.hint),int(e.rb.mask),e.legacy,hcBrotliz3_theDict.Load());e.createTerminalBackwardReferences(h,bytes,pos);h.releaseTerminal()\n } else {\n'+a,1)
a='\te.createBackwardReferences(bytes, pos)\n\tif e.probe != nil';assert o.count(a)==1
o=o.replace(a,'\te.createBackwardReferences(bytes, pos)\n}\n\tif e.probe != nil',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
# Prove original dense hot functions are byte-identical after gofmt.
for a,b in [('func hcBrotliz3_newHasher(','type hcBrotliz3_hashTables struct'),('func (h *hcBrotliz3_hasher) store(', 'func hcBrotliz3_matchLen'),('func (h *hcBrotliz3_hasher) findLongestMatch(','// searchStaticDictionary is SearchInStaticDictionary'),('func (e *hcBrotliz3_encoder) createBackwardReferences(', 'type hcBrotliz3_bitWriter struct')]:
 old=section(a,b);start=o.index(a);end=o.index(b,start)
 if 'store(' in a:
  # inserted sparse source appears between original store and matchLen.
  end=o.index('type hcBrotliz3_terminalTable struct',start)
 assert old.strip()==o[start:end].strip(),a
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
