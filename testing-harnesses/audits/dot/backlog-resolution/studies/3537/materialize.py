import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
needle='type EROFSView struct {';assert needle in s;s=s.replace(needle,needle+'\n composeMetadata bool',1)
needle='layout == 4 && v.incompat&4 == 0';assert needle in s;s=s.replace(needle,'layout == 4 && v.incompat&4 == 0 && (!v.composeMetadata || erofs16(b, 4)&0xf000 != 0x8000)',1)
needle='case 4:\n\t\tif n.u&^uint32(31) != 0 {';assert needle in s;s=s.replace(needle,'case 4:\n if v.incompat&4==0{return erofsBad("metadata-only inode has no data map")}\n\t\tif n.u&^uint32(31) != 0 {',1)
s+='\n'+p.joinpath('metadata.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
