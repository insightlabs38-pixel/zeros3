import pathlib,sys,difflib,subprocess,os
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:100],o.count(a));o=o.replace(a,b,1)
one('func runDataset(args []string) {',(d/'implementation.txt').read_text()+'\nfunc runDataset(args []string) {')
one('       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/','       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/\n       zeros3 dataset zarr-tree [flags] -create|-expect GENERATION CATALOG.json TREE-UUID|new')
one('[]string{"columns", "align", "zarr"}','[]string{"columns", "align", "zarr", "zarr-tree"}')
one('''\tworkers := new(int)
\tswitch mode {''','''\tworkers := new(int)
    var createTree *bool
    var expectTree *uint64
\tswitch mode {''')
one('''\tcase "zarr":
\t\tworkers = f.Int("workers", 8, "objects made at once (1..32)")''','''\tcase "zarr":
\t\tworkers = f.Int("workers", 8, "objects made at once (1..32)")
    case "zarr-tree":
        createTree=f.Bool("create",false,"create a dedicated immutable Zarr tree")
        expectTree=f.Uint64("expect",0,"replace a dedicated Zarr tree only at this generation")''')
one('map[string]int{"columns": 2, "align": 1, "zarr": 2}','map[string]int{"columns": 2, "align": 1, "zarr": 2, "zarr-tree":2}')
one('''\tif mode == "align" {
\t\tres, err = datasetAlign(cfg, refs)
\t} else {''','''\tif mode == "align" {
\t\tres, err = datasetAlign(cfg, refs)
    } else if mode=="zarr-tree" {
        z,err:=datasetZarrTree(cfg,refs,f.Arg(1),*createTree,*expectTree)
        fail(err)
        volPrint(z)
        return
\t} else {''')
o=subprocess.run([os.environ.get('GOFMT','gofmt')],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
