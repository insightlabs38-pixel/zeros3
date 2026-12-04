#!/usr/bin/env python3
"""Generate independent and composable MA31 source variants."""
import argparse
from pathlib import Path
a=argparse.ArgumentParser()
a.add_argument('base',type=Path)
a.add_argument('features')
q=a.parse_args()
s=q.base.read_text()
def once(x,y):
 global s
 if s.count(x)!=1: raise ValueError((s.count(x),x))
 s=s.replace(x,y,1)
if 'dec' in q.features.split(','):
 once('\tsha     map[string][32]byte\n}', '}')
 once('rootSHA: c.Rep.Members[0].SHA, sha: map[string][32]byte{}, nodes:', 'rootSHA: c.Rep.Members[0].SHA, nodes:')
 once('func (s *merkleDec) get(id string) ([]byte, []string, error) {\n\tvar sum [32]byte', 'func (s *merkleDec) component(id string) ([32]byte, bool) {\n\tvar sum [32]byte')
 once('''	} else {
		return nil, nil, fmt.Errorf("%w: native node %x", errRepMissing, id[:min(len(id), 6)])
	}
	p, err := s.c.getAny(sum)''','''	} else {
		return sum, false
	}
	return sum, true
}

func (s *merkleDec) get(id string) ([]byte, []string, error) {
	sum, ok := s.component(id)
	if !ok {
		return nil, nil, fmt.Errorf("%w: native node %x", errRepMissing, id[:min(len(id), 6)])
	}
	p, err := s.c.getAny(sum)''')
 once('\ts.sha[id] = sum\n', '')
 once('return merkleWalk(s, s.root, func(id string, _ []byte) error { emit(s.sha[id]); return nil })','''return merkleWalk(s, s.root, func(id string, _ []byte) error {
		// get has validated this same identity against the immutable request map.
		sum, _ := s.component(id)
		emit(sum)
		return nil
	})''')
if 'walk' in q.features.split(','):
 once('''		for i := len(kids) - 1; i >= 0; i-- {
			stack = append(stack, kids[i])
		}
	}
	return nil
}

// merkleSnapshot''','''		for i := len(kids) - 1; i >= 0; i-- {
			if kids[i] != "" {
				stack = append(stack, kids[i])
			}
		}
	}
	return nil
}

// merkleSnapshot''')
 once('''			for i := len(kids) - 1; i >= 0; i-- {
				stack = append(stack, kids[i])
			}
		}
	}
	root := m.nodes[0]''','''			for i := len(kids) - 1; i >= 0; i-- {
				if kids[i] != "" {
					stack = append(stack, kids[i])
				}
			}
		}
	}
	root := m.nodes[0]''')
if 'scan' in q.features.split(','):
 once('func merkleKids(p []byte) ([]string, error) {','''func merkleKids(p []byte) ([]string, error) {
	return merkleParseKids(p, true)
}

// The initial scan validates shape without retaining intra-record IDs.
func merkleParseKids(p []byte, keep bool) ([]string, error) {''')
 once('''		kids := make([]string, 16)
		for i := 0; i < 16; i++ {''','''		var kids []string
		if keep {
			kids = make([]string, 16)
		}
		for i := 0; i < 16; i++ {''')
 once('			kids[i] = string(p[q+n : q+n+int(l)])','''			if keep {
				kids[i] = string(p[q+n : q+n+int(l)])
			}''')
 once('if _, err := merkleKids(pl); err != nil', 'if _, err := merkleParseKids(pl, false); err != nil')
 once('''		if len(m.nodes) == 0 { // the first record is the root: it names the native hash
			for tag := byte(1); tag <= 4; tag++ {
				if h := merkleHashes[tag]; string(h.sum(pl)) == m.root {''','''		sum := sha256.Sum256(pl)
		native := func(tag byte, h merkleHash) string {
			switch tag {
			case 3:
				return string(sum[:])
			case 4:
				return string(sum[:16])
			default:
				return string(h.sum(pl))
			}
		}
		if len(m.nodes) == 0 { // the first record is the root: it names the native hash
			for tag := byte(1); tag <= 4; tag++ {
				if h := merkleHashes[tag]; native(tag, h) == m.root {''')
 once('id := string(m.h.sum(pl))', 'id := native(m.tag, m.h)')
 once('merkleNode{id: id, sha: sha256.Sum256(pl), off:', 'merkleNode{id: id, sha: sum, off:')
if 'tarhash' in q.features.split(','):
 once('''	cn, _, err := b.env.reconstruct(id, ch)
	if err != nil || cn != esz {''','''	childRep, err := b.env.load(id, 1, nil)
	if err != nil || childRep.Size != esz {
		return repMember{}, false, nil
	}
	// ch is already the proof sink; the digest of unframed bytes was unused.
	if err := b.env.run(id, childRep, 1, nil, ch); err != nil {''')
if 'elf' in q.features.split(','):
 once('''	for i := range int64(count) {
		var entry [headerSize]byte
		if err := repReadFullAt(src, entry[:], int64(table)+i*headerSize); err != nil {
			return nil, err
		}
		kind := order.Uint32(entry[4:8])
		if kind == 0 || kind == 8 { // SHT_NULL and SHT_NOBITS occupy no file bytes.
			continue
		}
		start, length := order.Uint64(entry[24:32]), order.Uint64(entry[32:40])
		if start > uint64(size) || length > uint64(size)-start {
			return nil, errRepUnsupported
		}
		if length > 0 {
			edges = append(edges, int64(start), int64(start+length))
		}
	}''','''	const batch = 64
	var stripe [batch * headerSize]byte
	for i := int64(0); i < int64(count); {
		n := min(int64(batch), int64(count)-i)
		raw := stripe[:n*headerSize]
		offset := int64(table)+i*headerSize
		whole := repReadFullAt(src, raw, offset) == nil
		for j := int64(0); j < n; j++ {
			entry := raw[j*headerSize:(j+1)*headerSize]
			if !whole { // retain the reference path and its first error in this stripe
				if err := repReadFullAt(src, entry, offset+j*headerSize); err != nil {
					return nil, err
				}
			}
			kind := order.Uint32(entry[4:8])
			if kind == 0 || kind == 8 { // SHT_NULL and SHT_NOBITS occupy no file bytes.
				continue
			}
			start, length := order.Uint64(entry[24:32]), order.Uint64(entry[32:40])
			if start > uint64(size) || length > uint64(size)-start {
				return nil, errRepUnsupported
			}
			if length > 0 {
				edges = append(edges, int64(start), int64(start+length))
			}
		}
		i += n
	}''')
if 'zsunit' in q.features.split(','):
 once('''	var packedUnits int64
	for i, n := range result.UnitSizes {''','''	var packedUnits int64
	var unit []byte
	for i, n := range result.UnitSizes {''')
 once('''		data := make([]byte, n)
		if _, err := io.ReadFull(units, data); err != nil {''','''		if cap(unit) < int(n) {
			unit = make([]byte, n)
		}
		// Unit copies inline bytes into metadata and stages any other bytes
		// synchronously, like the production CDC view passed to putChunk.
		data := unit[:n]
		if _, err := io.ReadFull(units, data); err != nil {''')
if 'preorder' in q.features.split(','):
 once('\tbyID  map[string]int32\n}', '\tbyID  map[string]int32\n\tpreorder bool\n}')
 once('''	var buf []byte
	for p < size {''','''	var buf []byte
	expected := []string{m.root}
	canonical := true
	dropVisited := func() {
		for len(expected) > 0 {
			id := expected[len(expected)-1]
			if _, ok := m.byID[id]; id != "" && !ok {
				break
			}
			expected = expected[:len(expected)-1]
		}
	}
	for p < size {''')
 # The validation-only scanner still needs actual child IDs on the direct arm.
 if 'scan' in q.features.split(','):
  old='''		if _, err := merkleParseKids(pl, false); err != nil {'''
  new='''		kids, err := merkleParseKids(pl, canonical && (len(m.nodes) == 0 || m.tag == 3))
		if err != nil {'''
 else:
  old='''		if _, err := merkleKids(pl); err != nil {'''
  new='''		kids, err := merkleKids(pl)
		if err != nil {'''
 once(old,new)
 once('''		m.byID[id] = int32(len(m.nodes))
		m.nodes = append(m.nodes, merkleNode{''','''		if canonical {
			dropVisited()
			if m.tag != 3 || len(expected) == 0 || expected[len(expected)-1] != id {
				canonical = false
				expected = nil
			} else {
				expected = expected[:len(expected)-1]
				for i := len(kids) - 1; i >= 0; i-- {
					if kids[i] != "" {
						expected = append(expected, kids[i])
					}
				}
				if len(expected) > 1<<14 { // bound metadata for the speculative order proof
					canonical = false
					expected = nil
				}
			}
		}
		m.byID[id] = int32(len(m.nodes))
		m.nodes = append(m.nodes, merkleNode{''')
 once('''		return nil, fmt.Errorf("%w: Merkle snapshot has no root node", errRepUnsupported)
	}
	return m, nil''','''		return nil, fmt.Errorf("%w: Merkle snapshot has no root node", errRepUnsupported)
	}
	dropVisited()
	m.preorder = canonical && len(expected) == 0
	return m, nil''')
 once('''	var fresh []int32
	var reused []string
	{
		stack := []string{m.root}''','''	var fresh []int32
	var reused []string
	if direct && m.preorder {
		// The streaming scan proved this exact visited-once order, including
		// every referenced ID. Retain the later content proof and write pass.
		fresh = make([]int32, len(m.nodes))
		for i := range fresh {
			fresh[i] = int32(i)
		}
	} else {
		stack := []string{m.root}''')
if 'ahead' in q.features.split(','):
 once('func scanMerkle(src io.ReaderAt, size int64) (*merkleScan, error) {','''// merkleScanWindow amortizes tiny sequential ReaderAt calls only in the
// inspection pass. The later DAG visits keep the original random-access source.
type merkleScanWindow struct {
	src io.ReaderAt
	size, start int64
	buf []byte
	valid int
}

func (w *merkleScanWindow) ReadAt(p []byte, off int64) (int, error) {
	i := off - w.start
	if i >= 0 && i <= int64(w.valid) && int64(len(p)) <= int64(w.valid)-i {
		return copy(p, w.buf[i:]), nil
	}
	if len(p) >= cap(w.buf) || off < 0 || int64(len(p)) > w.size-off {
		return w.src.ReadAt(p, off)
	}
	b := w.buf[:min(int64(cap(w.buf)),w.size-off)]
	n, err := w.src.ReadAt(b, off)
	w.valid = 0
	if err == nil && n == len(b) {
		w.start, w.valid = off, n
		return copy(p, b), nil
	}
	// A speculative extent has no authority over the original exact read.
	return w.src.ReadAt(p, off)
}

func scanMerkle(src io.ReaderAt, size int64) (*merkleScan, error) {''')
 once('''	p += int64(rl)
	m := &merkleScan{src: src, root: string(rootID), byID: map[string]int32{}}''','''	p += int64(rl)
	m := &merkleScan{src: src, root: string(rootID), byID: map[string]int32{}}
	read := src
	if size >= 64<<10 {
		read = &merkleScanWindow{src: src, size: size, buf: make([]byte, 32<<10)}
	}''')
 once('ln, _ := src.ReadAt(lb[:], p)', 'ln, _ := read.ReadAt(lb[:], p)')
 once('repReadFullAt(src, pl, p+int64(n))', 'repReadFullAt(read, pl, p+int64(n))')
print(s,end='')
