from pathlib import Path
import re,sys
base, root = map(Path,sys.argv[1:])
s=base.read_text()
def replace(src, old, new):
    assert src.count(old)==1, (old[:120],src.count(old))
    return src.replace(old,new)
def between(src, a,b):
    i=src.index(a)
    return i,src.index(b,i)
a,b=between(s,'func repCLreadAt(', '// Port source: zeros3-z3/clrz3/file.go\nfunc (f *repCLFile) colWidth')
ref=s[a:b]
for orig,new in [('repCLreadAt','read114Reference'),('repCLParse','parse114Reference'),('parseRoot','parseRoot114Reference'),('parseTables','parseTables114Reference'),('repCLsortRegions','sortRegions114Reference'),('rootLen','rootLen114Reference')]:
    ref=re.sub(r'\b'+orig+r'\b',new,ref)
u,v=between(s,'func repCLvalidatePhysicalBodies(', '// Port source: zeros3-z3/clrz3/heap.go\n// BlobBytes')
bodref=s[u:v].replace('repCLvalidatePhysicalBodies','body114Reference',1)
(root/'tools'/'reference114_test.go').write_text('package main\n\nimport ("encoding/binary"; "io"; "math/bits"; "sort")\n\n'+ref+'\n'+bodref)
def parser(src, names, layout, scratch):
    a,b=between(src,'func repCLreadAt(', '// Port source: zeros3-z3/clrz3/file.go\nfunc (f *repCLFile) colWidth')
    x=src[a:b]
    if names:
        x=replace(x,'''		name := string(b[:8])
		for j := 0; j < 8; j++ {
			if b[j] == 0 {
				name = string(b[:j])
				break
			}
		}''','''		nameEnd := bytes.IndexByte(b[:8], 0)
		if nameEnd < 0 {
			nameEnd = 8
		}
		name := string(b[:nameEnd])''')
        x=replace(x,'''	f.MetaVer = string(vb[:vlen])
	for i := 0; i < int(vlen); i++ {
		if vb[i] == 0 {
			f.MetaVer = string(vb[:i])
			break
		}
	}''','''	verEnd := bytes.IndexByte(vb[:vlen], 0)
	if verEnd < 0 {
		verEnd = int(vlen)
	}
	f.MetaVer = string(vb[:verEnd])''')
    if layout:
        x=replace(x,'\tfor i := 0; i < nsec; i++ {','\tf.Secs = make([]repPESection, 0, nsec)\n\tfor i := 0; i < nsec; i++ {')
        x=replace(x,'\tpos := f.MetaOff + 16 + vlen + 4','\tif ns > 0 {\n\t\tf.Streams = make([]repCLStream, 0, ns)\n\t}\n\tpos := f.MetaOff + 16 + vlen + 4')
        x=replace(x,'\tf.Excised = []repCLRegion{{0, f.SizeOfHeaders}, {f.CLIOff, 72}}\n\trootEnd := f.MetaOff + f.rootLen()\n\tf.Excised = append(f.Excised, repCLRegion{f.MetaOff, rootEnd - f.MetaOff}, repCLRegion{f.Tab.Off, f.TabData - f.Tab.Off})',
                    '\trootEnd := f.MetaOff + f.rootLen()\n\tf.Excised = []repCLRegion{{0, f.SizeOfHeaders}, {f.CLIOff, 72}, {f.MetaOff, rootEnd - f.MetaOff}, {f.Tab.Off, f.TabData - f.Tab.Off}}')
        x=replace(x,'''	f.TabData = pos
	for i := 0; i < repCLNumTables; i++ {
		tb := &f.Tables[i]
		o := 0
		for _, c := range repCLschema[i] {
			w := f.colWidth(c)
			tb.Cols = append(tb.Cols, repCLColLayout{o, w})
			o += w
		}''','''	f.TabData = pos
	var ncol int
	for _, defs := range repCLschema {
		ncol += len(defs)
	}
	cols := make([]repCLColLayout, ncol)
	for i := 0; i < repCLNumTables; i++ {
		tb := &f.Tables[i]
		schema := repCLschema[i]
		if len(schema) > 0 {
			tb.Cols = cols[:len(schema):len(schema)]
			cols = cols[len(schema):]
		}
		o := 0
		for j, c := range schema {
			w := f.colWidth(c)
			tb.Cols[j] = repCLColLayout{o, w}
			o += w
		}''')
    if scratch:
        x=replace(x,'func repCLreadAt(ra io.ReaderAt, size, off int64, n int)', 'func repCLreadAt(ra io.ReaderAt, size, off int64, n int, scratch []byte)')
        x=replace(x,'\tb := make([]byte, n)','''	// ReaderAt does not retain p. Keep fresh-buffer behavior on short reads.
	b := scratch
	if n > cap(b) {
		b = make([]byte, n)
	} else {
		b = b[:n:n]
		clear(b)
	}''')
        x=replace(x,'\tf := &repCLFile{Size: size}','\tf := &repCLFile{Size: size}\n\tvar scratch [260]byte')
        calls={'repCLreadAt(ra, size, 0, 0x40)','repCLreadAt(ra, size, pe, 24)','repCLreadAt(ra, size, pe+24, int(optSize))','repCLreadAt(ra, size, secOff, 40*nsec)','repCLreadAt(ra, size, f.CLIOff, 72)','f.parseRoot(ra, lim)','f.parseTables(ra, lim)'}
        for c in calls: x=replace(x,c,c[:-1]+', scratch[:])')
        x=x.replace('parseRoot(ra io.ReaderAt, lim repCLLimits)', 'parseRoot(ra io.ReaderAt, lim repCLLimits, scratch []byte)')
        x=x.replace('parseTables(ra io.ReaderAt, lim repCLLimits)', 'parseTables(ra io.ReaderAt, lim repCLLimits, scratch []byte)')
        calls={'repCLreadAt(ra, f.Size, f.MetaOff, 16)','repCLreadAt(ra, f.Size, f.MetaOff+16, int(vlen)+4)','repCLreadAt(ra, f.Size, pos, 8)','repCLreadAt(ra, f.Size, pos+8, int(min(36, f.Size-pos-8)))','repCLreadAt(ra, f.Size, t.Off, 24)','repCLreadAt(ra, f.Size, t.Off+24, 4*nv)'}
        for c in calls: x=replace(x,c,c[:-1]+', scratch)')
    return src[:a]+x+src[b:]
def body(src, monotone):
    a,b=between(src,'func repCLvalidatePhysicalBodies(', '// Port source: zeros3-z3/clrz3/heap.go\n// BlobBytes')
    x=src[a:b]
    x=replace(x,'sort.SliceStable(order, func(a, b int) bool { return bodies[order[a]].Body.Off < bodies[order[b]].Body.Off })','slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(bodies[a].Body.Off, bodies[b].Body.Off) })')
    if monotone:
        x=replace(x,'''	checked := make(map[int64]bool)
	for i := range bodies {''','''	monotone := true
	var prev int64
	var seen bool
	for i := range bodies {
		b := &bodies[i]
		if b.Opaque {
			continue
		}
		if seen && b.Body.Off < prev {
			monotone = false
			break
		}
		prev, seen = b.Body.Off, true
	}
	var checked map[int64]bool
	if !monotone {
		checked = make(map[int64]bool)
	}
	var lastOff int64
	var lastSeen, lastGood bool
	for i := range bodies {''')
        x=replace(x,'''		if good, ok := checked[b.Body.Off]; ok {
			b.Opaque = !good
			continue
		}''','''		if monotone {
			if lastSeen && b.Body.Off == lastOff {
				b.Opaque = !lastGood
				continue
			}
		} else if good, ok := checked[b.Body.Off]; ok {
			b.Opaque = !good
			continue
		}''')
        x=replace(x,'''		checked[b.Body.Off] = good
		b.Opaque = !good''','''		if monotone {
			lastOff, lastSeen, lastGood = b.Body.Off, true, good
		} else {
			checked[b.Body.Off] = good
		}
		b.Opaque = !good''')
        x=replace(x,'''	order := make([]int, 0, len(bodies))
	for i := range bodies {
		if !bodies[i].Opaque {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(bodies[a].Body.Off, bodies[b].Body.Off) })
	end, off := int64(0), int64(-1)
	for _, i := range order {
		b := &bodies[i]''','''	var order []int
	n := len(bodies)
	if !monotone {
		order = make([]int, 0, n)
		for i := range bodies {
			if !bodies[i].Opaque {
				order = append(order, i)
			}
		}
		slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(bodies[a].Body.Off, bodies[b].Body.Off) })
		n = len(order)
	}
	end, off := int64(0), int64(-1)
	for i := 0; i < n; i++ {
		j := i
		if !monotone {
			j = order[i]
		}
		b := &bodies[j]
		if b.Opaque {
			continue
		}''')
    return src[:a]+x+src[b:]
vs={
'base':s, 'names':parser(s,1,0,0),'layout':parser(s,0,1,0),'scratch':parser(s,0,0,1),'parse':parser(s,1,1,1),
'typed':body(s,0),'body':body(s,1),'both':body(parser(s,1,1,1),1)}
for name,q in vs.items():
    sub=root/name
    sub.mkdir(exist_ok=True)
    (sub/'zeros3.go').write_text(q)
