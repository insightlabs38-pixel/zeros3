from pathlib import Path
import sys
p=Path(sys.argv[1]); source=(p/'ownedcompact/zeros3.go').read_text()
a=source.index('func repDXDecodeFrom('); z=source.index('\n// Port source:',a)
f=source[a:z]
x=f.index('\n\tslotCount := 0'); y=f.index('\n\t// Offset identities',x)
f=f[:x]+'''
	// Walking appends to fixed 8 KiB slabs; both phase order and global
	// Prev ordinals are unchanged. Avoid reserving a full flattened copy.
	const shift = 9
	const slab = 1 << shift
	var slots [][]repDXrestoreSlot
	slotCount := 0
	w, err := repDXwalkSourceVisit(f, repDXownedWalkSource(buf), repDXWalkOpts{Masked: true, Offsets: true, Debug: true}, func(s repDXSlot) error {
		if slotCount & (slab-1) == 0 {
			slots = append(slots, make([]repDXrestoreSlot, slab))
		}
		slots[slotCount>>shift][slotCount&(slab-1)] = repDXrestoreSlot{uint32(s.Off), s.Prev, s.Val, s.Len, s.Enc, s.Space, s.Kind}
		slotCount++
		return nil
	}, true)
	if err != nil {
		return nil, err
	}'''+f[y:]
f=f.replace('for i := range slots {', 'for i := 0; i < slotCount; i++ {')
f=f.replace('&slots[i]', '&slots[i>>shift][i&(slab-1)]')
f=f.replace('slots[s.Prev].Val', 'slots[s.Prev>>shift][s.Prev&(slab-1)].Val')
(p/'pages/zeros3.go').write_text(source[:a]+f+source[z:])
