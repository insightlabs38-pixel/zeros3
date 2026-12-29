import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent; old=pathlib.Path(sys.argv[1]).read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
s=old
replace('if flags&0x3f != 0 {','if flags&0x3c != 0 {')
replace('filter, e := xzStreamVLI(body)\n\t\tif e != nil || filter != 0x21 {','leads, e := readXZStreamLeads(body, int(flags&3))\n\t\tif e != nil { return res, e }\n\t\tfilter, e := xzStreamVLI(body)\n\t\tif e != nil || filter != 0x21 {')
replace('q, e := workspace.decode(io.NewSectionReader(r, pos+hs, coded), out, raw, int(d64))','var pipe xzStreamLeadWriter\n\t\tif len(leads)>0 { pipe = xzStreamLeadWriter{stages:leads,out:out};out=&pipe }\n\t\tq, e := workspace.decode(io.NewSectionReader(r, pos+hs, coded), out, raw, int(d64))')
replace('var wantCheck [32]byte','if len(leads)>0 {\n\t\t\tif e:=pipe.finish();e!=nil { return res, e }; if pipe.emitted!=raw {return res, fmt.Errorf("XZ leading filter size")}\n\t\t}\n\t\tvar wantCheck [32]byte')
s+='\n'+p.joinpath('leads.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
