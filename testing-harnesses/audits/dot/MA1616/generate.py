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
s=p.read_text()
a=s.index('func (s *Store) writeJournalPartPages(')
b=s.index('const multipartAdoptFeature',a)
t=s[a:b]
x='''	publish := func(body []byte) (sum [32]byte, err error) {'''
assert t.count(x)==1
t=t.replace(x,'''	var existing []byte
	publish := func(body []byte) (sum [32]byte, err error) {''')
x='''		prior, err := readBoundedFile(path, journalPartPageLimit)'''
assert t.count(x)==1
t=t.replace(x,'''		var prior []byte
		if ma1614Mode&4!=0 {
			prior,err=ma1616ReadPage(path,len(body),&existing)
		} else {prior,err=readBoundedFile(path,journalPartPageLimit)}''')
x='''	read := func(sum [32]byte, want string) ([]byte, int, error) {
		path := filepath.Join(dir, hex.EncodeToString(sum[:]))
		body, err := readBoundedFile(path, journalPartPageLimit)'''
assert t.count(x)==1
t=t.replace(x,'''	var leaf []byte
	read := func(sum [32]byte, want string, expected int) ([]byte, int, error) {
		path := filepath.Join(dir, hex.EncodeToString(sum[:]))
		var body []byte
		var err error
		if ma1614Mode&4!=0&&expected>0 {body,err=ma1616ReadPage(path,expected,&leaf)
		}else{body,err=readBoundedFile(path,journalPartPageLimit)}''')
t=t.replace('read(root, journalPartPageIndex)','read(root, journalPartPageIndex,0)')
x='''		body, n, err := read([32]byte(child), journalPartPageLeaf)'''
assert t.count(x)==1
t=t.replace(x,'''		expected:=min(count-len(refs),journalPartPageRows)
		body,n,err:=read([32]byte(child),journalPartPageLeaf,journalPartPageHeader+expected*journalPartPageRow)''')
helper='''
// Read immutable, expected-size page bytes into reusable scratch. The
// original bounded scan remains the fallback when actual size differs.
func ma1616ReadPage(path string,expected int,scratch *[]byte)([]byte,error){
	f,e:=os.Open(path)
	if e!=nil{return nil,e}
	n:=expected+1
	*scratch=slices.Grow((*scratch)[:0],n)[:n]
	got,e:=io.ReadFull(f,*scratch)
	f.Close()
	if got==expected && e==io.ErrUnexpectedEOF {
		return (*scratch)[:expected:expected],nil
	}
	return readBoundedFile(path,journalPartPageLimit)
}

'''
p.write_text(s[:a]+t+helper+s[b:])
