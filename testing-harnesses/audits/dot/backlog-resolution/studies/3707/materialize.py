import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func (s *Store) VolumeImportNixTransport(');b=old.index('\n// zstdDecodeContextReader',a);f=old[a:b]
assert f.count('case "none", "gzip", "bzip2":')==1
f=f.replace('case "none", "gzip", "bzip2":','case "none", "gzip", "bzip2", "zstd":')
needle='''	} else {
		br := bufio.NewReaderSize(section, 64<<10)'''
assert f.count(needle)==1
f=f.replace(needle,'''	} else if n.Compression == "zstd" {
        block:=w.head.geo.block()
        batch:=min(n.NarSize,max(block,int64(1<<20)))
        sink:=nixTransportZstdSink{ctx:ctx,w:w,receipt:&res,h:sha256.New(),buf:make([]byte,batch),want:n.NarSize,block:block}
        stats,e:=decodeZstdStream(ctx,section,&sink,n.NarSize,repZSLimits{})
        if e!=nil{return res,e}
        if stats.Consumed!=n.FileSize||stats.Decoded!=n.NarSize{return res,nixNarBad("transport decoded or wire size")}
        if e=sink.finish(n.NarHash);e!=nil{return res,e}
	} else {
		br := bufio.NewReaderSize(section, 64<<10)''',1)
s=old[:a]+f+old[b:]+'\n'+p.joinpath('sink.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
