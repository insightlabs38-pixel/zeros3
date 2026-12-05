#!/usr/bin/env python3
"""Apply only named encoder experiments to the pinned standalone source."""
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
modes=set(sys.argv[3].split(",")) if len(sys.argv)>3 else set()
def replace(old,new):
 global src
 assert src.count(old)==1,(src.count(old),old)
 src=src.replace(old,new)
if "writer" in modes:
 replace('_, s.err = s.out.Write(s.e.w.buf)\n\ts.e.w.buf', '''n, err := s.out.Write(s.e.w.buf)
	if err == nil && n != len(s.e.w.buf) {
		err = io.ErrShortWrite
	}
	s.err = err
	s.e.w.buf''')
 replace('\t\t\ts.emit()\n\t\t\tif force', '\t\t\ts.emit()\n\t\t\tif s.err != nil { return s.err }\n\t\t\tif force')
if "bits" in modes:
 i=src.index('func (w *hcBrotliz3_bitWriter) write('); j=src.index('\n}\n',i)+3
 original=src[i:j]
 old='''	w.acc |= v << w.nacc
	w.nacc += n
	for w.nacc >= 8 {
'''
 new='''	w.acc |= v << w.nacc
	w.nacc += n
	if w.nacc >= 32 {
		w.buf = binary.LittleEndian.AppendUint32(w.buf,uint32(w.acc))
		w.acc >>= 32
		w.nacc -= 32
	}
	for w.nacc >= 8 {
'''
 assert original.count(old)==1
 replace(original,original.replace(old,new))
if "entropy" in modes:
 replace("\tbits       []uint16\n}\n\nfunc hcBrotliz3_newBlockEncoder", "\tbits       []uint16\n}\n\nfunc hcBrotliz3_newBlockEncoder")
 replace('''	b.depths = make([]uint8, n*b.alpha)
	b.bits = make([]uint16, n*b.alpha)
''','''	if len(b.depths) != n*b.alpha {
		b.depths = make([]uint8, n*b.alpha)
		b.bits = make([]uint16, n*b.alpha)
	}
''')
 replace('''	lit.storeCodes(w, mb.litH, mb.nLitH, 256, sc)
	cmd.storeCodes(w, mb.cmdH, mb.nCmdH, hcBrotliz3_numCommandSymbols, sc)
	dist.storeCodes(w, mb.distH, mb.nDistH, hcBrotliz3_numDistSymbols, sc)
''','''	// Common single-histogram metablunks borrow disjoint stack-backed entropy tables.
	var litDepth [256]uint8
	var litBits [256]uint16
	var cmdDepth [hcBrotliz3_numCommandSymbols]uint8
	var cmdBits [hcBrotliz3_numCommandSymbols]uint16
	var distDepth [hcBrotliz3_numDistSymbols]uint8
	var distBits [hcBrotliz3_numDistSymbols]uint16
	if mb.nLitH == 1 { lit.depths, lit.bits=litDepth[:],litBits[:] }
	if mb.nCmdH == 1 { cmd.depths, cmd.bits=cmdDepth[:],cmdBits[:] }
	if mb.nDistH == 1 { dist.depths,dist.bits=distDepth[:],distBits[:] }
	lit.storeCodes(w, mb.litH, mb.nLitH, 256, sc)
	cmd.storeCodes(w, mb.cmdH, mb.nCmdH, hcBrotliz3_numCommandSymbols, sc)
	dist.storeCodes(w, mb.distH, mb.nDistH, hcBrotliz3_numDistSymbols, sc)
'''.replace("metablunks","meta-blocks"))
if "prune" in modes:
 replace("\t\tfor stage := 0; stage < 2; stage++ {",'''		stages := 2
		if len(body) < 1<<16 { stages = 1 }
		for stage := 0; stage < stages; stage++ {''')
layout="sparse" if "sparse" in modes else "grow" if "grow" in modes else ""
if layout:
 replace('''		e.h = hcBrotliz3_newHasher(e.quality, e.lgwin, int(e.hint), int(e.rb.mask), e.legacy, hcBrotliz3_theDict.Load())
''','''		var work *hcBrotliz3_probeWork
		if e.probe != nil {work = e.probe.work}
		e.h = hcBrotliz3_newHasher(e.quality, e.lgwin, int(e.hint), int(e.rb.mask), e.legacy, hcBrotliz3_theDict.Load(),work)
''')
 replace('''	t           *hcBrotliz3_hashTables
	mask''','''	t           *hcBrotliz3_hashTables
	work        *hcBrotliz3_probeWork
	mask''')
 replace('''legacy bool, dict *hcBrotliz3_encDict) *hcBrotliz3_hasher {''','''legacy bool, dict *hcBrotliz3_encDict, work *hcBrotliz3_probeWork) *hcBrotliz3_hasher {''')
 kind='''h.work=work
		n:=1<<bucketBits
		b:=n<<h.blockBits
		t:=&work.table
		if cap(t.num)<n {t.num=make([]uint16,n)}else{t.num=t.num[:n];clear(t.num)}
		if cap(t.buckets)<b {t.buckets=make([]uint32,b)}else{t.buckets=t.buckets[:b]}
		h.t,h.num,h.buckets=t,t.num,t.buckets
		return h'''
 if layout=="sparse":
  kind='''h.work=work
		n:=1<<bucketBits
		if cap(work.table.num)<n {work.table.num=make([]uint16,n)}else{work.table.num=work.table.num[:n];clear(work.table.num)}
		if cap(work.small)<n*8{work.small=make([]uint32,n*8)}else{work.small=work.small[:n*8]}
		if cap(work.head)<n{work.head=make([]uint32,n)}else{work.head=work.head[:n];clear(work.head)}
		work.spill=work.spill[:0]
		h.num=work.table.num
		return h'''
 replace("\t// Bucket contents are only read below their counters,","	if work != nil {\n\t\t"+kind+"\n\t}\n\t// Bucket contents are only read below their counters,")
 if layout=="grow":
  replace("\t\thcBrotliz3_hasherPool.Put(h.t)","\t\tif h.work == nil { hcBrotliz3_hasherPool.Put(h.t) }")
 sep="small,head,spill []uint32" if layout=="sparse" else ""
 replace("var hcBrotliz3_hasherPool sync.Pool",'''
// probeWork is owned by one sequential Derive walk; it is never returned to a shared pool.
type hcBrotliz3_probeWork struct {
	table hcBrotliz3_hashTables
	'''+sep+'''
}
var hcBrotliz3_hasherPool sync.Pool''')
 replace('''type hcBrotliz3_cmdProbe struct {
	exp''','''type hcBrotliz3_cmdProbe struct {
	work *hcBrotliz3_probeWork
	exp''')
 replace("\tbigFirst := len(body) >= 1<<20","\tvar work *hcBrotliz3_probeWork\n\tif len(body) < 1<<16 { work = &hcBrotliz3_probeWork{} }\n\tbigFirst := len(body) >= 1<<20")
 replace("if r.matches(payload, body, hcBrotliz3_newCmdProbe(tr)) {","probe:=hcBrotliz3_newCmdProbe(tr)\n\t\t\t\t\t\t\t\tprobe.work=work\n\t\t\t\t\t\t\t\tif r.matches(payload, body, probe) {")
 if layout=="sparse":
  add='''// Inline the first eight collision slots. A promoted row retains exactly the original ring geometry.
func (h *hcBrotliz3_hasher) bucket(key uint32) []uint32 {
    if h.work == nil {return h.buckets[key<<h.blockBits:(key+1)<<h.blockBits]}
    w:=h.work
    if head:=w.head[key];head!=0{return w.spill[head-1:head-1+h.blockSize]}
    return w.small[key*8:key*8+8]
}
func (h *hcBrotliz3_hasher) pushBucket(key uint32, bucket []uint32, at uint32) {
    slot:=uint32(h.num[key])&h.blockMask
    if slot>=uint32(len(bucket)){
        w:=h.work
        offset:=len(w.spill)
        w.spill=slices.Grow(w.spill,int(h.blockSize))
        w.spill=w.spill[:offset+int(h.blockSize)]
        w.head[key]=uint32(offset+1)
        dst:=w.spill[offset:]
        copy(dst,bucket)
        bucket=dst
    }
    bucket[slot]=at
    h.num[key]++
}
'''
  replace("func (h *hcBrotliz3_hasher) store(data []byte, ix int) {",add+"\nfunc (h *hcBrotliz3_hasher) store(data []byte, ix int) {")
  replace("\tkey := h.key(data, ix)\n\toff :=","\tkey := h.key(data, ix)\n\tif h.work!=nil {h.pushBucket(key,h.bucket(key),uint32(ix));return}\n\toff :=")
  replace("bucket := h.buckets[key<<h.blockBits : (key+1)<<h.blockBits]","bucket := h.bucket(key)")
  replace("bucket[uint32(h.num[key])&h.blockMask] = uint32(cur)\n\th.num[key]++","if h.work!=nil {h.pushBucket(key,bucket,uint32(cur))} else { bucket[uint32(h.num[key])&h.blockMask] = uint32(cur); h.num[key]++ }")
if "probes" in modes:
 replace('exp: tr.Cmds, stored: map[int]bool{}','exp: tr.Cmds')
 replace('p.stored[b.Start] = true','if p.stored == nil { p.stored = make(map[int]bool) }\n\t\t\tp.stored[b.Start] = true')
 replace("\tbigFirst := len(body) >= 1<<20","\ttemplate := hcBrotliz3_newCmdProbe(tr)\n\tbigFirst := len(body) >= 1<<20")
 if layout:
  replace("probe:=hcBrotliz3_newCmdProbe(tr)\n","probe:=*template\n")
  replace("if r.matches(payload, body, probe) {", "if r.matches(payload, body, &probe) {")
 else:
  replace("if r.matches(payload, body, hcBrotliz3_newCmdProbe(tr)) {","probe:=*template\nif r.matches(payload, body, &probe) {")
if "delay" in modes:
 assert layout=="sparse" and "probes" in modes
 replace("if len(body) < 1<<16 { work = &hcBrotliz3_probeWork{} }","sparseEligible := len(body) >= 1<<14 && len(body) < 1<<16")
 n=src.index("probe:=*template")
 k=src.index("return r, true",n)
 end=src.index("\n\t\t\t\t\t\t\t\t}",k)+len("\n\t\t\t\t\t\t\t\t}")
 target=src[n:end]
 replace(target,target+"\n\t\t\t\t\t\t\t\tif sparseEligible && work == nil { work = &hcBrotliz3_probeWork{} }")
if "slots4" in modes or "slots16" in modes:
 assert layout=="sparse"
 n="4" if "slots4" in modes else "16"
 old="if cap(work.small)<n*8{work.small=make([]uint32,n*8)}else{work.small=work.small[:n*8]}"
 replace(old,old.replace("n*8","n*"+n))
 replace("return w.small[key*8:key*8+8]","return w.small[key*"+n+":key*"+n+"+"+n+"]")
 replace("Inline the first eight collision slots.", "Inline the first "+n+" collision slots.")
Path(sys.argv[2]).write_text(src)
