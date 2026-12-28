import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();k=s.index('type TIFFGeoReferenceInfo struct {');j=s.index('\n}',k);s=s[:j]+'\n Tree,Path string\n Generation uint64\n Root [32]byte\n IFD int\n Width,Height uint64'+s[j:]
marker='tags := v.info.Directories[ifd].Tags';assert s.count(marker)==1;s=s.replace(marker,'out.Tree,out.Path,out.Generation,out.Root,out.IFD=v.info.Tree,v.info.Path,v.info.Generation,v.info.Root,ifd\n out.Width,out.Height=v.info.Directories[ifd].Width,v.info.Directories[ifd].Height\n '+marker,1)
s+=pathlib.Path('studies/3109/window.go.txt').read_text()+'\n';pathlib.Path(sys.argv[2]).write_text(s)
