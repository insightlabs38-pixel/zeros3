from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) writeJournalPartPages(')
b=s.index('func (s *Store) multipartPageRefs(',a)
x=s[a:b]
i=x.index('\t\tf, err := os.Open(path)')
j=x.index('\n\t\treturn sum, nil',i)
assert 'prior = make([]byte, 0, len(body)+1)' in x[i:j]
x=x[:i]+'''		same,err:=exactImmutablePageFile(path,body,&prior,0)
		if os.IsNotExist(err) {return sum,writeFileDurable(filepath.Join(s.root,"tmp"),path,body)}
		if err!=nil{return sum,err}
		if !same{return sum,errors.New("existing multipart page has a mismatched digest")}
'''.rstrip()+x[j:]
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) buildSnapshotPages(')
b=s.index('func (s *Store) decodeStoredSnapshot(',a)
x=s[a:b]
i=x.index('\t\tf, err := os.Open(path)')
j=x.index('\n\t\treturn nil\n\t})',i)
assert 'scratch = make([]byte, 0, metaPageLimit+1)' in x[i:j]
x=x[:i]+'''		same,err:=exactImmutablePageFile(path,body,&scratch,metaPageLimit+1)
		if os.IsNotExist(err) {return writeFileDurable(filepath.Join(s.root,"tmp"),path,body)}
		if err!=nil{return err}
		if !same{return fmt.Errorf("%w: existing shared snapshot page differs",errSnapshotCorrupt)}
'''.rstrip()+x[j:]
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) writeJournalPartPages(')
helper='''// exactImmutablePageFile compares the whole existing body, including its
// exact length. It reads at most len(want)+1 bytes. The caller owns the
// scratch for the duration of a single publication and decides whether
// a missing file should be written or reported.
func exactImmutablePageFile(path string,want []byte, scratch *[]byte, reserve int)(bool,error) {
	f,err:=os.Open(path)
	if err!=nil{return false,err}
	defer f.Close()
	need:=len(want)+1
	if cap(*scratch)<need{*scratch=make([]byte,0,max(need,reserve))}
	buf:=(*scratch)[:need]
	n,err:=io.ReadFull(f,buf)
	if err!=nil&&!errors.Is(err,io.EOF)&&!errors.Is(err,io.ErrUnexpectedEOF){return false,err}
	return n==len(want)&&bytes.Equal(buf[:n],want),nil
}

'''
p.write_text(s[:a]+helper+s[a:])
