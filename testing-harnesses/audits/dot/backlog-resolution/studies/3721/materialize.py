import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func (s *Store) VolumeImportNixTransport(')
b=old.index('\n// Checked single-stream XZ',a)
f=old[a:b]
assert f.count('case "none", "gzip", "bzip2":')==1
f=f.replace('case "none", "gzip", "bzip2":','case "none", "gzip", "bzip2", "xz":')
needle='''\t} else {
\t\tbr := bufio.NewReaderSize(section, 64<<10)'''
assert f.count(needle)==1
f=f.replace(needle,'''\t} else if n.Compression == "xz" {
        block:=w.head.geo.block()
        batch:=min(n.NarSize,max(block,int64(1<<20)))
        sink:=nixTransportXZSink{ctx:ctx,w:w,receipt:&res,buf:make([]byte,batch),want:n.NarSize,block:block}
        stats,e:=DecodeXZSingleStream(ctx,section,n.FileSize,n.NarSize,n.FileSize,patchMaxDict,hex.EncodeToString(n.NarHash[:]),&sink)
        if e!=nil{return res,e}
        if stats.Decoded!=n.NarSize||stats.SHA256!=n.NarHash{return res,nixNarBad("transport decoded identity")}
        if e=sink.finish();e!=nil{return res,e}
\t} else {
\t\tbr := bufio.NewReaderSize(section, 64<<10)''',1)
s=old[:a]+f+old[b:]+'\n'+p.joinpath('sink.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
