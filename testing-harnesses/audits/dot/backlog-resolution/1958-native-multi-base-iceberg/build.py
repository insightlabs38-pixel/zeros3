import pathlib,sys,difflib,subprocess
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:100],o.count(a));o=o.replace(a,b,1)
one('bergVersion   = 1','bergVersion   = 1\n\tbergVersionMulti = 2')
one('Base      string               `json:"base,omitempty"` // the state that the destination must have','Base      string               `json:"base,omitempty"` // the state that the destination must have\n\tBases []string `json:"bases,omitempty"` // V2: accepted exact earlier states')
one('Base      string `json:"base,omitempty"`\n\tSnapshots int','Base      string `json:"base,omitempty"`\n\tBases []string `json:"bases,omitempty"`\n\tSnapshots int')
one('// IcebergExported is what an export wrote.',(d/'base-helpers.txt').read_text()+'\n// IcebergExported is what an export wrote.')
one('(x.Format != bergFormat || x.Version != bergVersion)','(x.Format != bergFormat || !x.validBaseVersion())')
one('f.Base && x.Base == ""','f.Base && !x.hasBase()')
a=o.index('func bergExport(cfg syncClientConfig, uri, out, base, compression string)')
b=o.index('\n\tname, err := bergFind(cfg, uri)',a)
o=o[:a]+'''func bergExport(cfg syncClientConfig, uri, out, base, compression string) (res *IcebergExported, err error) {
	var bases []string
	if base!=""{bases=[]string{base}}
	return bergExportBases(cfg,uri,out,bases,compression)
}
func bergExportBases(cfg syncClientConfig,uri,out string,bases []string,compression string)(res *IcebergExported,err error){
	if _,err:=os.Lstat(out);err==nil{return nil,fmt.Errorf("%s exists",out)}
	have:=map[string]IcebergFile{}
	var was *IcebergExport
	states:=make([]string,0,len(bases))
	for _,base:=range bases{
		x,_,done,e:=readBergExport(base)
		if e!=nil{return nil,e}
		h,e:=bergBaseInventory(x)
		e=errors.Join(e,done());if e!=nil{return nil,e}
		if slices.Contains(states,x.State){return nil,fmt.Errorf("%w: duplicate earlier state %s",errBergBase,x.State)}
		states=append(states,x.State)
		if was==nil{was=x;have=h;continue}
		if was.UUID!=x.UUID||was.Table!=x.Table{return nil,fmt.Errorf("%w: earlier exports belong to different tables",errBergBase)}
		for p,f:=range have{
			v,ok:=h[p];if !ok||v.Size!=f.Size||v.SHA256!=f.SHA256{delete(have,p)}
		}
	}
''' +o[b:]
one('x.Base = was.State\n\t}', '''if len(states)==1{x.Base=was.State}else{
			x.Version=bergVersionMulti
			slices.Sort(states);x.Bases=states
		}
	}''')
one('Base: x.Base, Snapshots: len(x.Snapshots)','Base: x.Base, Bases: x.Bases, Snapshots: len(x.Snapshots)')
one('case newest == "" && ex.Base != "":','case newest == "" && ex.hasBase():')
one('m.to, ex.Base)\n\tcase newest != "" && (state == "" || state != ex.Base):','m.to, ex.baseDescription())\n\tcase newest != "" && !ex.acceptsBase(state):')
one('export [-base FILE] -out FILE TABLE    the table as one file; without what an earlier export has','export [-base FILE ...] -out FILE TABLE    the table as one file; omit content common to all named earlier exports')
one('var ref, out, base, to, compression string','var ref, out, to, compression string\n\tvar bases []string')
one('f.StringVar(&base, "base", "", "")','f.Func("base","earlier export or index (repeatable)",func(v string)error{if v==""{return errors.New("empty base file")};bases=append(bases,v);return nil})')
one('return bergExport(cfg.Dest, at, out, base, compression)','return bergExportBases(cfg.Dest, at, out, bases, compression)')
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
