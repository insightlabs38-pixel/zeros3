import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
i=s.index('\n\tlevels := make([]verityLevel',s.index('func (s *Store) VolumeBuildVerity('));j=s.index('\n\tres.RootHash =',i)
s=s[:i]+'''\n hashRoot,hashed,e:=verityBuildTree(ctx,r,o.Offset,g,salt,func(b []byte,off int64)error{n,e:=w.WriteAt(b,off);if n!=len(b)||e!=nil{return cmp.Or(e,io.ErrShortWrite)};return nil})
 if e!=nil{return res,e};res.HashedBytes=hashed
'''+s[j:]
s+='\n'+p.joinpath('image.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
