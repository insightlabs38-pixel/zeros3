import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
rep('func fastaViewWire(ctx context.Context, r *FileTreeFileReader, expected [32]byte) error {\n\th := sha256.New()\n\tbuf := make([]byte, 65536)', 'func fastaViewWire(ctx context.Context, r *FileTreeFileReader, expected [32]byte) error {\n\th := sha256.New()\n\tbuf := make([]byte, min(int64(65536), r.Info.Size))')
rep('r := bufio.NewReaderSize(io.NewSectionReader(core, end, core.Info.Size-end), 65536)','r := bufio.NewReaderSize(io.NewSectionReader(core, end, core.Info.Size-end), int(min(int64(65536), core.Info.Size-end)))')
rep('h1, h2 := sha256.New(), sha256.New()\n\tscratch := make([]byte, 65536)','h1, h2 := sha256.New(), sha256.New()\n\tscratch := make([]byte, min(int64(65536), v.size))')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
