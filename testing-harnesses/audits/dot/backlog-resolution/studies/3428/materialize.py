import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('"unicode/utf8"','"unicode/utf16"\n "unicode/utf8"')
one('type ExtFSView struct {','type ExtFSView struct {\n partition int\n sector int64')
one('type volArgs struct {','type volArgs struct {\n fsPartition int\n fsSector,fsGPTBudget int64')
one('fsPath := f.String("path", "/", "path within selected filesystem (links are not followed)")','fsPath:=f.String("path","/","path within selected filesystem (links are not followed)")\n fsPartition:=f.Int("partition",0,"verified GPT partition index (alternative to filesystem byte offsets)")\n fsSector:=f.Int64("sector-bytes",0,"GPT sector bytes 512 or 4096 (zero auto)")\n fsGPTBudget:=f.Int64("gpt-budget",64<<20,"maximum bytes in each GPT table")')
one('va := volArgs{fsPath: *fsPath, fsOff: int64(fsOff), fsLength: int64(fsLength), fsVerify: *fsVerify,','va:=volArgs{fsPath:*fsPath,fsOff:int64(fsOff),fsLength:int64(fsLength),fsVerify:*fsVerify,fsPartition:*fsPartition,fsSector:*fsSector,fsGPTBudget:*fsGPTBudget,')
one('  fs-stat [-gen N] [-fs-offset BYTES] [-fs-length BYTES] [-path PATH] VOLUME','  fs-stat [-gen N] [-fs-offset BYTES] [-fs-length BYTES] [-path PATH] VOLUME\n                                                       or select -partition N [-sector-bytes 512|4096]')
one('if cmd == "fs-project" {\n\t\tres, e := s.ProjectExtFS(id, a.gen, ExtFSProjectionOptions{Offset: a.fsOff, Length: a.fsLength, Path: a.fsPath, Verify: a.fsVerify})','if cmd=="fs-project"{\n if a.fsPartition!=0||a.fsSector!=0{v,e:=s.selectedExtFS(id,a);if e!=nil{return e};defer v.Close();res,e:=s.ProjectExtFS(id,v.owner.Root().Gen,ExtFSProjectionOptions{Offset:v.offset,Length:v.size,Path:a.fsPath,Verify:a.fsVerify});if e!=nil{return e};return json.NewEncoder(os.Stdout).Encode(res)}\n res,e:=s.ProjectExtFS(id,a.gen,ExtFSProjectionOptions{Offset:a.fsOff,Length:a.fsLength,Path:a.fsPath,Verify:a.fsVerify})')
one('v, e := s.VolumeOpenExtFS(id, a.gen, a.fsOff, a.fsLength)','v,e:=s.selectedExtFS(id,a)')
one('"filesystem_offset": a.fsOff, "filesystem_length": v.size,','"filesystem_offset":v.offset,"filesystem_length":v.size,"partition":v.partition,"sector_bytes":v.sector,')
one('Disk images (qcow2, raw) as generations of a volume, on an offline store (-store DIR) or its server (-endpoint URL).','Disk images (qcow2, raw) as generations of a volume, on an offline store (-store DIR) or its server (-endpoint URL).\n  gpt-inspect -gen N -sector-bytes 512|4096 VOLUME     verify both GPT tables of a native volume (offline)')
# Scope the runImage change to its own function, not other CLI switches.
i=s.index('func runImage(args []string) {');a=s[:i];b=s[i:];needle='cmd := args[0]';assert needle in b;b=b.replace(needle,needle+'\n if cmd=="gpt-inspect"{runImageGPTInspect(args[1:]);return}',1);s=a+b
s+='\n'+p.joinpath('gpt.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
