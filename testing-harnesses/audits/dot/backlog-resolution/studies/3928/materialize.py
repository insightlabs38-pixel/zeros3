from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();a=old.index('func runTree(args []string) {')
s=old[:a]+p.joinpath('cli.go.txt').read_text()+'\n'+old[a:]
needle='\tcmd := args[0]\n\tc, ok := treeCommands[cmd]'
assert s.count(needle)==1
s=s.replace(needle,'\tcmd := args[0]\n if cmd=="metadata-proof"||cmd=="metadata-proof-verify"{treeFail(runTreeMetadataProofCLI(cmd,args[1:]));return}\n\tc, ok := treeCommands[cmd]')
needle='  stat TREE PATH | extents TREE PATH'
s=s.replace(needle,needle+'\n  metadata-proof -gen N -scope PATH:stat|xattrs|list|both -max-wire N -max-rows N -max-variable N TREE\n                                          local proof bytes to stdout; root receipt to stderr\n  metadata-proof-verify -gen N -commit SHA -scope PATH:MODE -max-wire N -max-rows N -max-variable N [-proof FILE|-] TREE\n                                          verified metadata JSON, no store required')
a=s.index('type ftCLIProofScopes');b=s.index('func (r *FileTreeReader) showXattrs',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
