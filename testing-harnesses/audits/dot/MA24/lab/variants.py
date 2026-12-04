from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
flags=sys.argv[3].split(',')
def replace(a,b):
 global s
 assert s.count(a)==1, (s.count(a),a[:120])
 s=s.replace(a,b)
def scoped(start, end, a,b):
 global s
 st=s.index(start)
 en=s.index(end,st)
 p=s[st:en]
 assert p.count(a)==1,(p.count(a),a)
 s=s[:st]+p.replace(a,b)+s[en:]
if 'hash' in flags:
 replace('b := append([]byte("zeros3/projection/content/v1\\x00"), id.sha[:]...)', '''var scratch [256]byte
	b := append(append(scratch[:0], "zeros3/projection/content/v1\\x00"...), id.sha[:]...)''')
 replace('func projectionLeafNumber(boundary [32]byte, key string) int {\n', '''func projectionLeafNumber(boundary [32]byte, key string) int {
	const domain = "zeros3/projection/key/v1\\x00"
	var scratch [256]byte
	if len(key) <= len(scratch)-len(domain)-len(boundary) {
		b := append(append(append(scratch[:0], domain...), boundary[:]...), key...)
		d := sha256.Sum256(b)
		return int(binary.BigEndian.Uint16(d[:2]))
	}
''')
 replace('buf := append([]byte("zeros3/projection/entry/v1\\x00"), boundary[:]...)', '''var scratch [256]byte
	buf := append(append(scratch[:0], "zeros3/projection/entry/v1\\x00"...), boundary[:]...)''')
if 'single' in flags:
 replace('''	lvl := namespaceProjectionDepth
	changed := make(map[int][32]byte, len(leaves))''','''	if len(leaves) == 1 {
		for id, rows := range leaves {
			sum := projectionLeaf(rows)
			if commit {
				if len(rows) > 0 {
					t.leaves[id] = rows
				} else {
					delete(t.leaves, id)
				}
			}
			for lvl := namespaceProjectionDepth; lvl > 0; lvl-- {
				if commit {
					t.levels[lvl][id] = sum
				}
				parent := id / namespaceProjectionWidth
				start := parent * namespaceProjectionWidth
				children := *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])
				children[id-start] = sum
				sum = projectionBranch(lvl-1, &children)
				id = parent
			}
			if commit {
				t.levels[0][0] = sum
			}
			return sum
		}
	}
	lvl := namespaceProjectionDepth
	changed := make(map[int][32]byte, len(leaves))''')
if 'prefix' in flags:
 scoped('func projectionChangedKeys(', 'type projectionCacheEntry', '''	add := func(b, k string) error {
		p := scope.fullPrefix()
''', '''	p := scope.fullPrefix()
	add := func(b, k string) error {
''')
if 'dry' in flags:
 scoped('func planReplicationNamespace(', 'func printDryRunNamespace(', '''	simulatedPresent := map[string]bool{}
''','''	simulatedPresent := map[string]bool{}
	effectiveMissing := map[string]bool{}
''')
 scoped('func planReplicationNamespace(', 'func printDryRunNamespace(', '''		effectiveMissing := map[string]bool{}''','''		clear(effectiveMissing)''')

if 'drygen' in flags:
 start,end='func planReplicationNamespace(', 'func printDryRunNamespace('
 scoped(start,end,'simulatedPresent := map[string]bool{}','firstUse := make(map[string]int)')
 scoped(start,end,'for _, obj := range objects {','for index, obj := range objects {\n\t\tgeneration := index + 1')
 scoped(start,end,'\t\teffectiveMissing := map[string]bool{}\n','')
 scoped(start,end,'p.missing[d.SHA256] && !simulatedPresent[d.SHA256]','p.missing[d.SHA256] && firstUse[d.SHA256] == 0')
 scoped(start,end,'\t\t\t\teffectiveMissing[d.SHA256] = true\n','')
 scoped(start,end,'simulatedPresent[d.SHA256] = true','firstUse[d.SHA256] = generation')
 scoped(start,end,'if effectiveMissing[c.SHA256] {','if firstUse[c.SHA256] == generation {')
if 'repair' in flags:
 replace('''	note := func(subject string, chunks []chunkRef) {
		seen := make(map[string]bool, len(chunks))
		for _, c := range chunks {
			if seen[c.SHA256] {
				continue
			}
			seen[c.SHA256] = true
			if f, ok := want[c.SHA256]; ok {''','''	seen := make(map[string]bool)
	note := func(subject string, chunks []chunkRef) {
		clear(seen)
		for _, c := range chunks {
			if f, ok := want[c.SHA256]; ok && !seen[c.SHA256] {
				seen[c.SHA256] = true''')
if 'skip' in flags or 'sparse' in flags:
 orig='''	for level := namespaceProjectionDepth - 1; level >= 0; level-- {
		down := t.levels[level+1]
		for n := range t.levels[level] {
			t.levels[level][n] = projectionBranch(level, (*[namespaceProjectionWidth][32]byte)(down[n*namespaceProjectionWidth:]))
		}
	}'''
 replace(orig,'''	// Only descend through parents with a populated child.
	var mask [namespaceProjectionBatch / namespaceProjectionWidth / 64]uint64
	for id := range t.leaves {
		p := id / namespaceProjectionWidth
		mask[p/64] |= uint64(1) << (p % 64)
	}
	for level := namespaceProjectionDepth - 1; level >= 0; level-- {
		var next [len(mask)]uint64
		for block, word := range mask[:max(1, (1<<(4*level))/64)] {
			for ; word != 0; word &= word - 1 {
				id := block*64 + bits.TrailingZeros64(word)
				children := t.projectionChildren(level+1, id*namespaceProjectionWidth)
				t.levels[level][id] = projectionBranch(level, &children)
				p := id / namespaceProjectionWidth
				next[p/64] |= uint64(1) << (p % 64)
			}
		}
		mask = next
	}''')
 replace('func (t *projectionTree) root() [32]byte {', '''func (t *projectionTree) projectionChildren(level, start int) [namespaceProjectionWidth][32]byte {
	return *(*[namespaceProjectionWidth][32]byte)(t.levels[level][start:])
}

func (t *projectionTree) root() [32]byte {''')
if 'sparse' in flags:
 replace('''	levels   [namespaceProjectionDepth + 1][][32]byte
	leaves   map[int][]projectionRow''','''	levels   [namespaceProjectionDepth + 1][][32]byte
	pages    map[int]*projectionDigestPage
	leaves   map[int][]projectionRow''')
 replace('''	for level := range t.levels {
		t.levels[level] = make([][32]byte, 1<<(4*level))
	}''','''	for level := 0; level < namespaceProjectionDepth; level++ {
		t.levels[level] = make([][32]byte, 1<<(4*level))
	}
	t.pages = make(map[int]*projectionDigestPage)''')
 replace('''	t.pages = make(map[int]*projectionDigestPage)
	for n, entries := range t.leaves {''','''	// Do not allocate temporary sparse pages for already dense inputs.
	var occupied [namespaceProjectionBatch / namespaceProjectionWidth / 64]uint64
	pages := 0
	for id := range t.leaves {
		p := id / namespaceProjectionWidth
		bit := uint64(1) << (p % 64)
		if occupied[p/64]&bit == 0 {
			occupied[p/64] |= bit
			pages++
		}
	}
	if pages >= namespaceProjectionBatch/namespaceProjectionWidth/4 {
		t.levels[namespaceProjectionDepth] = make([][32]byte, namespaceProjectionBatch)
	} else {
		t.pages = make(map[int]*projectionDigestPage, pages)
	}
	for n, entries := range t.leaves {''')
 replace('t.levels[namespaceProjectionDepth][n] = projectionLeaf(entries)','t.setProjectionDigest(namespaceProjectionDepth, n, projectionLeaf(entries))')
 orig='''func (t *projectionTree) projectionChildren(level, start int) [namespaceProjectionWidth][32]byte {
	return *(*[namespaceProjectionWidth][32]byte)(t.levels[level][start:])
}'''
 replace(orig,'''type projectionDigestPage struct {
	hashes [namespaceProjectionWidth][32]byte
	count int
}

func (t *projectionTree) projectionChildren(level, start int) [namespaceProjectionWidth][32]byte {
	if level == namespaceProjectionDepth && t.pages != nil {
		if page := t.pages[start/namespaceProjectionWidth]; page != nil {
			return page.hashes
		}
		return [namespaceProjectionWidth][32]byte{}
	}
	return *(*[namespaceProjectionWidth][32]byte)(t.levels[level][start:])
}

func (t *projectionTree) setProjectionDigest(level, id int, sum [32]byte) {
	if level != namespaceProjectionDepth || t.pages == nil {
		t.levels[level][id] = sum
		return
	}
	p, off := id/namespaceProjectionWidth, id%namespaceProjectionWidth
	page := t.pages[p]
	if page == nil {
		if sum == ([32]byte{}) {
			return
		}
		page = new(projectionDigestPage)
		t.pages[p] = page
	}
	if page.hashes[off] == ([32]byte{}) {
		if sum != ([32]byte{}) {
			page.count++
		}
	} else if sum == ([32]byte{}) {
		page.count--
	}
	page.hashes[off] = sum
	if page.count == 0 {
		delete(t.pages, p)
	}
	// Promote once many pages would offset the savings from sparsity.
	if len(t.pages) >= namespaceProjectionBatch/namespaceProjectionWidth/4 {
		dense := make([][32]byte, namespaceProjectionBatch)
		for i, page := range t.pages {
			copy(dense[i*namespaceProjectionWidth:], page.hashes[:])
		}
		t.levels[level], t.pages = dense, nil
	}
}''')
 # Native proof range and exact known geometry stay fixed.
 replace('children := t.levels[level+1][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth]', 'children := t.projectionChildren(level+1, id*namespaceProjectionWidth)')
 # Both slow and single paths use the abstraction; those blocks have different receivers of the hash.
 replace('t.levels[lvl][id] = sum\n\t\t\t}', 't.setProjectionDigest(lvl, id, sum)\n\t\t\t}')
 replace('children := *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])\n\t\t\tfor i', 'children := t.projectionChildren(lvl, start)\n\t\t\tfor i')
 if 'single' in flags:
  replace('t.levels[lvl][id] = sum\n\t\t\t\t}', 't.setProjectionDigest(lvl, id, sum)\n\t\t\t\t}')
  replace('children := *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])\n\t\t\t\tchildren', 'children := t.projectionChildren(lvl, start)\n\t\t\t\tchildren')
Path(sys.argv[2]).write_text(s)
