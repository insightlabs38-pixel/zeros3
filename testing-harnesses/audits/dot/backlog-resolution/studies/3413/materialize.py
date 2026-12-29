import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('  fs-read [-gen N] [-fs-offset BYTES] [-fs-length BYTES] -path PATH [-offset BYTES] [-length BYTES] VOLUME','  fs-project [-gen N] [-fs-offset BYTES] [-fs-length BYTES] [-path DIR] [-fs-verify] VOLUME\n                                                       atomically publish a sparse logical FileTree, preserving supported metadata\n  fs-read [-gen N] [-fs-offset BYTES] [-fs-length BYTES] -path PATH [-offset BYTES] [-length BYTES] VOLUME')
one('fsPath := f.String("path", "/", "path within selected filesystem (links are not followed)")','fsPath:=f.String("path","/","path within selected filesystem (links are not followed)")\n fsVerify:=f.Bool("fs-verify",false,"compare projected regular-file bytes before atomic publication")')
one('case "import-diff":\n\t\twrites, creates = true, *asVol == ""','case "import-diff":\n writes,creates=true,*asVol==""\n case "fs-project":writes=true')
one('va := volArgs{fsPath: *fsPath, fsOff: int64(fsOff), fsLength: int64(fsLength),','va:=volArgs{fsPath:*fsPath,fsOff:int64(fsOff),fsLength:int64(fsLength),fsVerify:*fsVerify,')
one('type volArgs struct {','type volArgs struct {\n fsVerify bool')
one('case "fs-stat", "fs-list", "fs-read":\n\t\treturn s.extFSCommand(cmd, arg, a)','case "fs-stat","fs-list","fs-read","fs-project":return s.extFSCommand(cmd,arg,a)')
one('func (s *Store) extFSCommand(cmd, id string, a volArgs) error {','func(s *Store)extFSCommand(cmd,id string,a volArgs)error{\n if cmd=="fs-project"{res,e:=s.ProjectExtFS(id,a.gen,ExtFSProjectionOptions{Offset:a.fsOff,Length:a.fsLength,Path:a.fsPath,Verify:a.fsVerify});if e!=nil{return e};return json.NewEncoder(os.Stdout).Encode(res)}')
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
