from pathlib import Path
import sys
src, dst, *flags = sys.argv[1:]
s = Path(src).read_text()
def sub(a,b,n=1):
 global s
 assert s.count(a)==n, (a[:60],s.count(a),n)
 s=s.replace(a,b)
if 'pair' in flags:
 sub('''	for pos, i := range p.order {
		n := 0
		if pos > 0 {
			n = common(i, p.order[pos-1]) + 1
		}
		if pos+1 < len(p.order) {
			if m := common(i, p.order[pos+1]) + 1; m > n {
				n = m
			}
		}''','''	prev := 0
	for pos, i := range p.order {
		next := 0
		if pos+1 < len(p.order) {
			next = common(i, p.order[pos+1]) + 1
		}
		n := max(prev, next)
		prev = next''')
if 'class' in flags:
 sub('''	p := &repIXPrefixIndex{k0: k0, ids: ids, order: make([]uint32, len(ids)), widths: make([]uint8, len(ids))}
	for i := range p.order {
		p.order[i] = uint32(i)
	}
	slices.SortFunc(p.order, func(a, b uint32) int { return bytes.Compare(ids[a][:], ids[b][:]) })
	common := func(a, b uint32) int {''','''	order := make([]uint32, len(ids))
	for i := range order {
		order[i] = uint32(i)
	}
	slices.SortFunc(order, func(a, b uint32) int { return bytes.Compare(ids[a][:], ids[b][:]) })
	return repIXPrefixFromOrder(ids, k0, order)
}

// repIXPrefixFromOrder takes ownership of an already identity-sorted order.
func repIXPrefixFromOrder(ids []repIXIdentity, k0 int, order []uint32) *repIXPrefixIndex {
	p := &repIXPrefixIndex{k0: k0, ids: ids, order: order, widths: make([]uint8, len(ids))}
	common := func(a, b uint32) int {''')
 sub('''		slices.SortFunc(order, func(a, b uint32) int { return cmp.Compare(handles[a], handles[b]) })
		distinct := true
		for i := 1; i < len(order); i++ {
			if handles[order[i-1]] == handles[order[i]] {''','''		hOrder := make([]uint32, len(order))
		for i := range hOrder {
			hOrder[i] = uint32(i)
		}
		slices.SortFunc(hOrder, func(a, b uint32) int { return cmp.Compare(handles[a], handles[b]) })
		distinct := true
		for i := 1; i < len(hOrder); i++ {
			if handles[hOrder[i-1]] == handles[hOrder[i]] {''')
 sub('''			c.handleOrder = order''', '			c.handleOrder = hOrder')
 sub('''			c.pi = repIXNewPrefixIndex(append([]repIXIdentity(nil), ids...), k0)
			return c
		}
		// Repeated handles retain the general legacy last-class/first-occurrence rule.
		slices.SortFunc(order, func(a, b uint32) int {
			if n := bytes.Compare(ids[a][:], ids[b][:]); n != 0 {
				return n
			}
			return cmp.Compare(a, b)
		})''','''			c.pi = repIXPrefixFromOrder(append([]repIXIdentity(nil), ids...), k0, order)
			return c
		}
		// Repeated handles still use the original identity/ordinal order.''')
if 'fast' in flags or 'bucket' in flags:
 sub('func (p *repIXPrefixIndex) Get(b []byte) (uint32, []byte, error) {','''func (p *repIXPrefixIndex) Get(b []byte) (uint32, []byte, error) {
	// A valid unique encoded prefix can only match the full-key lower bound
	// or its immediate predecessor. The original narrowing path still reports
	// the exact distinction between unknown, ambiguous and truncated inputs.
	if p.k0 > 0 && len(b) >= p.k0 {
		lo, hi := 0, len(p.order)
		/*BUCKET*/
		k := b[:min(len(b), 32)]
		l, h := lo, hi
		for l < h {
			m := int(uint(l+h) >> 1)
			if bytes.Compare(p.ids[p.order[m]][:], k) < 0 {
				l = m+1
			} else {
				h = m
			}
		}
		for j := max(lo, l-1); j <= l && j < hi; j++ {
			i := p.order[j]
			n := int(p.widths[i])
			if n <= 32 && n <= len(b) && bytes.Equal(p.ids[i][:n], b[:n]) {
				return i, b[n:], nil
			}
		}
	}
	return p.getNarrow(b)
}

func (p *repIXPrefixIndex) getNarrow(b []byte) (uint32, []byte, error) {''')
 if 'bucket' in flags:
  sub('	widths     []uint8  //', '	bucket     []uint32 // optional first-byte boundaries for large tables\n	widths     []uint8  //')
  sub('	common := func(a, b uint32) int {','''	if len(ids) >= 512 {
		p.bucket = make([]uint32, 257)
		j := 0
		for k := 0; k < 256; k++ {
			p.bucket[k] = uint32(j)
			for j < len(p.order) && int(ids[p.order[j]][0]) == k {
				j++
			}
		}
		p.bucket[256] = uint32(j)
	}
	common := func(a, b uint32) int {''')
  sub('/*BUCKET*/', 'if len(p.bucket) != 0 { k := int(b[0]); lo, hi = int(p.bucket[k]), int(p.bucket[k+1]) }')
 else: sub('/*BUCKET*/','')
if 'classsort' in flags:
 sub('\t// Stable ordering retains original occurrence order for repeated handles.\n\tsort.SliceStable(c.handles, func(i, j int) bool { return c.handles[i].h < c.handles[j].h })','\t// Class then ordinal is the construction sequence. Spell both out to\n\t// preserve repeated-handle order with the typed sorter.\n\tslices.SortFunc(c.handles, func(a, b repIXclassHandle) int {\n\t\tif n := cmp.Compare(a.h, b.h); n != 0 { return n }\n\t\tif n := cmp.Compare(a.class, b.class); n != 0 { return n }\n\t\treturn cmp.Compare(a.ordinal, b.ordinal)\n\t})')
if 'split' in flags:
 sub('func repIXSplitComp(c []byte, n int) (payload []byte, streams [][]byte, err error) {','''func repIXSplitComp(c []byte, n int) ([]byte, [][]byte, error) {
	out := make([][]byte, n)
	payload, err := repIXSplitCompInto(c, out)
	if err != nil {
		return nil, nil, err
	}
	return payload, out, nil
}

// repIXSplitCompInto borrows verified slices from the component. It commits
// them to the caller only after the complete length/header checks pass.
func repIXSplitCompInto(c []byte, streams [][]byte) ([]byte, error) {''')
 start=s.index('func repIXSplitCompInto('); end=s.index('\n// Port source:',start)
 split=s[start:end].replace('return nil, nil,','return nil,').replace('ls := make([]uint64, n)','var small [32]uint64\n\tls := small[:min(len(streams), len(small))]\n\tif len(streams) > len(small) { ls = make([]uint64, len(streams)) }').replace('payload, c = c[:pl], c[pl:]\n\tstreams = make([][]byte, n)','payload, c := c[:pl], c[pl:]').replace('return payload, streams, nil','return payload, nil')
 s=s[:start]+split+s[end:]
 sub('p, ss, err := repIXSplitComp(c, repDXnumStream)', 'p, err := repIXSplitCompInto(c, streams[:])')
 sub('	copy(streams[:], ss)\n','')
 sub('		payload, streams, err := repIXSplitComp(component, repCLNumStreams)', '		var streams [repCLNumStreams][]byte\n		payload, err := repIXSplitCompInto(component, streams[:])')
 sub('		part, streams, err := repIXSplitComp(component, repCLNumStreams)', '		var streams [repCLNumStreams][]byte\n		part, err := repIXSplitCompInto(component, streams[:])')
if 'pack' in flags:
 sub('	c := binary.AppendUvarint(nil, uint64(len(payload)))\n	for _, s := range streams {','''	total := len(payload) + repSSuvLen(uint64(len(payload)))
	for _, s := range streams {
		total += len(s) + repSSuvLen(uint64(len(s)))
	}
	c := binary.AppendUvarint(make([]byte, 0, total), uint64(len(payload)))
	for _, s := range streams {''')
if 'members' in flags:
 sub('out := &repObject{Kind: k, Size: size, Recipe: rec[:head:head]}','''out := &repObject{Kind: k, Size: size, Recipe: rec[:head:head]}
	if len(ids) != 0 {
		out.Members = make([]repMember, 0, len(ids))
	}''')
Path(dst).write_text(s)
