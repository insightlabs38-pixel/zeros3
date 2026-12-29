import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('  extents [-gen N] VOLUME                              allocated ranges, one JSON object per line','  fs-stat [-gen N] [-fs-offset BYTES] [-fs-length BYTES] [-path PATH] VOLUME\n  fs-list [-gen N] [-fs-offset BYTES] [-fs-length BYTES] [-path PATH] VOLUME\n  fs-read [-gen N] [-fs-offset BYTES] [-fs-length BYTES] -path PATH [-offset BYTES] [-length BYTES] VOLUME\n                                                       read-only local ext2/ext4 selected filesystem view; read emits bytes\n  extents [-gen N] VOLUME                              allocated ranges, one JSON object per line')
one('var size, off, length volSizeFlag','var size,off,length,fsOff,fsLength volSizeFlag\n fsPath:=f.String("path","/","path within selected filesystem (links are not followed)")\n f.Var(&fsOff,"fs-offset","filesystem start byte in volume")\n f.Var(&fsLength,"fs-length","filesystem view bytes (zero: remaining volume)")')
one('case "show", "generations", "read", "extents", "digest", "export", "bundle-export", "checkout", "changes", "export-diff":','case "show","generations","read","extents","digest","export","bundle-export","checkout","changes","export-diff","fs-stat","fs-list","fs-read":')
one('va := volArgs{gen: *gen, base: *base, expect: *expect, size: int64(size), off: int64(off), length: int64(length),','va:=volArgs{fsPath:*fsPath,fsOff:int64(fsOff),fsLength:int64(fsLength),gen:*gen,base:*base,expect:*expect,size:int64(size),off:int64(off),length:int64(length),')
one('if *endpoint != "" {\n\t\tapplyCredentialEnvFallback(f, accessKey, secretKey, region)\n\t\tvolFail(volClient','if *endpoint!=""{if strings.HasPrefix(cmd,"fs-"){volFail(extBad("filesystem view currently requires local store"));return}\n applyCredentialEnvFallback(f,accessKey,secretKey,region)\n volFail(volClient')
one('type volArgs struct {','type volArgs struct {\n fsPath string\n fsOff,fsLength int64')
one('case "read", "extents", "digest":\n\t\tif cmd == "digest" {','case "fs-stat","fs-list","fs-read":return s.extFSCommand(cmd,arg,a)\n case "read","extents","digest":\n if cmd=="digest"{')
s+='\n'+p.joinpath('cli.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
