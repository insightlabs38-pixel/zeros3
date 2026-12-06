from pathlib import Path
import sys
p=Path(sys.argv[1])
for src,dst in [('base','compact'),('owned','ownedcompact')]:
 b=(p/src/'zeros3.go').read_text()
 a=b.index('func repDXDecodeFrom('); z=b.index('\n// Port source:',a)
 s=b[a:z]
 s=s.replace('make([]repDXSlot, 0, slotCount)','make([]repDXrestoreSlot, 0, slotCount)')
 assert 'slots = append(slots, s)' in s
 s=s.replace('slots = append(slots, s)', 'slots = append(slots, repDXrestoreSlot{uint32(s.Off), s.Prev, s.Val, s.Len, s.Enc, s.Space, s.Kind})')
 s=s.replace('\n\tw.Slots = slots','')
 s=s.replace('w.Slots','slots')
 assert s.count('repDXputSlot(')==3
 s=s.replace('repDXputSlot(buf, s,', 'repDXputSlotValue(buf, int64(s.Off), s.Len, s.Enc,')
 t=b[:a]+'''// Replay only: the checked output is at most 32 MiB and the checked slot
// count is at most 4 Mi. Attribution (Cls) is not used during restoration.
type repDXrestoreSlot struct {
	Off uint32
	Prev int32
	Val uint32
	Len uint8
	Enc repDXEnc
	Space repDXSpace
	Kind repDXOffKind
}
'''+s+b[z:]
 needle='''func repDXputSlot(b []byte, s *repDXSlot, v uint32) error {
	p := b[s.Off : s.Off+int64(s.Len)]
	switch s.Enc {'''
 assert t.count(needle)==1
 t=t.replace(needle,'''func repDXputSlot(b []byte, s *repDXSlot, v uint32) error {
	return repDXputSlotValue(b, s.Off, s.Len, s.Enc, v)
}
func repDXputSlotValue(b []byte, off int64, nBytes uint8, enc repDXEnc, v uint32) error {
	p := b[off:off+int64(nBytes)]
	switch enc {''')
 a=t.index('func repDXputSlotValue'); z=t.index('\n// Port source:',a)
 t=t[:a]+t[a:z].replace('if s.Enc == repDXEncP1','if enc == repDXEncP1')+t[z:]
 (p/dst/'zeros3.go').write_text(t)
