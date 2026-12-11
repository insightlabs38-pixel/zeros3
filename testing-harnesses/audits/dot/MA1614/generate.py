from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go';s=p.read_text()
a=s.index('func (s *Store) writeJournalPartPages(')
b=s.index('const multipartAdoptFeature',a)
t=s[a:b]
t='var ma1614Mode int\n'+t
x='''	index := journalPartPage(journalPartPageIndex, len(refs))
	for page := range slices.Chunk(refs, journalPartPageRows) {
		leaf := journalPartPage(journalPartPageLeaf, len(page))'''
assert t.count(x)==1
t=t.replace(x,'''	index := journalPartPage(journalPartPageIndex, len(refs))
	if ma1614Mode&1!=0 {
		index=slices.Grow(index,(len(refs)+journalPartPageRows-1)/journalPartPageRows*sha256.Size)
	}
	for page := range slices.Chunk(refs, journalPartPageRows) {
		leaf := journalPartPage(journalPartPageLeaf, len(page))
		if ma1614Mode&1!=0 {leaf=slices.Grow(leaf,len(page)*journalPartPageRow)}''')
x='''		for row := range slices.Chunk(body, journalPartPageRow) {
			length := int64(binary.LittleEndian.Uint32(row[sha256.Size:]))
			total += length
			refs = append(refs, chunkRef{SHA256: hex.EncodeToString(row[:sha256.Size]), Length: length})
		}'''
assert t.count(x)==1
t=t.replace(x,'''		if ma1614Mode&2!=0 {
			var text strings.Builder
			const hexDigest=2*sha256.Size
			text.Grow(n*hexDigest)
			var enc [hexDigest]byte
			for row:=range slices.Chunk(body,journalPartPageRow) {
				hex.Encode(enc[:],row[:sha256.Size])
				text.Write(enc[:])
			}
			slab:=text.String()
			at:=0
			for row:=range slices.Chunk(body,journalPartPageRow) {
				length:=int64(binary.LittleEndian.Uint32(row[sha256.Size:]))
				total+=length
				refs=append(refs,chunkRef{SHA256:slab[at:at+hexDigest],Length:length})
				at+=hexDigest
			}
		} else {
'''+x+'''
		}''')
p.write_text(s[:a]+t+s[b:])
