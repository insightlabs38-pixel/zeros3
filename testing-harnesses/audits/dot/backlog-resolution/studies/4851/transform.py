import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
a='type PostgresPageDirectory struct{SourceSHA [32]byte;SourceBytes int64;FirstBlock uint32;Pages []PostgresPhysicalPage;PhysicalBytes int64}'
b='type PostgresPageDirectory struct{SourceSHA [32]byte;SourceBytes int64;FirstBlock,ChecksumVersion uint32;Pages []PostgresPhysicalPage;PhysicalBytes int64}'
assert s.count(a)==1;s=s.replace(a,b)
sig='func BuildPostgresPageDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,first uint32,maxSource int64,maxPages int)(*PostgresPageDirectory,error){'
new=sig+'return BuildPostgresPageDirectoryProfile(ctx,r,size,expected,first,1,maxSource,maxPages)}\n// BuildPostgresPageDirectoryProfile accepts an explicit producer checksum version;\n// version 0 retains exact source SHA and page geometry without claiming a page checksum proof.\nfunc BuildPostgresPageDirectoryProfile(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,first,checksumVersion uint32,maxSource int64,maxPages int)(*PostgresPageDirectory,error){'
assert s.count(sig)==1;s=s.replace(sig,new)
a='d:=&PostgresPageDirectory{SourceSHA:expected,SourceBytes:size,FirstBlock:first}'
assert s.count(a)==1;s=s.replace(a,'if checksumVersion>1{return bad("unsupported checksum version")};d:=&PostgresPageDirectory{SourceSHA:expected,SourceBytes:size,FirstBlock:first,ChecksumVersion:checksumVersion}')
a='c,ok:=postgresPageChecksum(p,v.Block);if !ok||c!=v.Checksum{return bad("page checksum")}'
assert s.count(a)==1;s=s.replace(a,'if checksumVersion==1{'+a+'}')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
