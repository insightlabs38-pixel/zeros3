from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) writeJournalPartPages(')
b=s.index('func (s *Store) multipartPageRefs(',a)
old=s[a:b]
base=old.replace('writeJournalPartPages(','ma2441WriteReserve(',1)
base=base.replace('index := journalPartPage(journalPartPageIndex, len(refs))',
'''index := make([]byte,0,journalPartPageHeader + ((len(refs)+journalPartPageRows-1)/journalPartPageRows)*sha256.Size)
	index=append(index,journalPartPageIndex...)
	index=binary.LittleEndian.AppendUint32(index,uint32(len(refs)))
	leaf := make([]byte,0,journalPartPageHeader+min(journalPartPageRows,len(refs))*journalPartPageRow)''')
base=base.replace('leaf := journalPartPage(journalPartPageLeaf, len(page))','leaf = append(leaf[:0],journalPartPageLeaf...)\n\t\tleaf=binary.LittleEndian.AppendUint32(leaf,uint32(len(page)))')
assert 'leaf=append' not in base or 'leaf=binary' in base
new=base.replace('ma2441WriteReserve(', 'ma2441WriteCompare(',1)
lo=new.index('\tpublish := ')
hi=new.index('\ttotal := ',lo)
assert 'readBoundedFile' in new[lo:hi]
new=new[:lo]+'''	var prior []byte
	publish := func(body []byte) (sum [32]byte, err error) {
		sum = sha256.Sum256(body)
		path := filepath.Join(dir, hex.EncodeToString(sum[:]))
		f,err:=os.Open(path)
		if os.IsNotExist(err){return sum,writeFileDurable(filepath.Join(s.root,"tmp"),path,body)}
		if err!=nil{return sum,err}
		defer f.Close()
		if cap(prior)<len(body)+1{prior=make([]byte,0,len(body)+1)}
		buf:=prior[:len(body)+1]
		n,err:=io.ReadFull(f,buf)
		if err!=nil&&!errors.Is(err,io.EOF)&&!errors.Is(err,io.ErrUnexpectedEOF){return sum,err}
		if n!=len(body)||!bytes.Equal(buf[:n],body) {
			return sum,errors.New("existing multipart page has a mismatched digest")
		}
		return sum,nil
	}
'''+new[hi:]
Path(sys.argv[2]).write_text('package main\nimport ("bytes";"crypto/sha256";"encoding/binary";"encoding/hex";"errors";"io";"os";"path/filepath";"slices")\n\n'+base+'\n'+new)
