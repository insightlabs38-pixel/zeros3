import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('blocks []pinnedFASTQBlock\n\tsize   int64','blocks []pinnedFASTQBlock\n recordBlocks []fastqRecordBlockIndex\n recordCount int\n recordBytes int64\n\tsize   int64')
head='func (s *Store) FileTreeOpenFASTQFile(ctx context.Context, id string, gen uint64, path string, root, manifestSHA, sourceSHA [32]byte, size int64, l FASTQFileLimits) (v *FASTQFileView, err error) {'
rep(head,head+'''
 return s.fileTreeOpenFASTQFileMode(ctx,id,gen,path,root,manifestSHA,sourceSHA,size,l,false)
}
func(s *Store) fileTreeOpenFASTQFileMode(ctx context.Context,id string,gen uint64,path string,root,manifestSHA,sourceSHA [32]byte,size int64,l FASTQFileLimits,indexRecords bool)(v *FASTQFileView,err error){''')
rep('view := &FASTQFileView{tree: rd, size: size, lim: l.Block}','view := &FASTQFileView{tree: rd, size: size, lim: l.Block,recordBytes:l.RecordBytes}')
rep('h.Write(decoded)\n\t\toff += q.Size','''h.Write(decoded)
  if indexRecords {
   b,e:=fastqRecordBlockDirectory(ctx,decoded,l.Block,l.RecordBytes);if e!=nil{return nil,e}
   if b.end>l.Records-view.recordCount{return fail("record projection count")}
   view.recordCount+=b.end;b.end=view.recordCount;view.recordBlocks=append(view.recordBlocks,b)
  }
  off += q.Size''')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
