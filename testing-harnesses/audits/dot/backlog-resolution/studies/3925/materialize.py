from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
a=old.index('func runTree(args []string) {')
s=old[:a]+p.joinpath('cli.go.txt').read_text()+'\n'+old[a:]
needle='\tcmd := args[0]\n\tc, ok := treeCommands[cmd]'
assert s.count(needle)==1
s=s.replace(needle,'\tcmd := args[0]\n if cmd=="proof"||cmd=="proof-verify"{treeFail(runTreeProofCLI(cmd,args[1:]));return}\n\tc, ok := treeCommands[cmd]')
needle='  cat [-offset N] [-length N] TREE PATH   bytes to stdout'
s=s.replace(needle,needle+'\n  proof -gen N -range PATH:OFF:LEN -max-wire N -max-output N TREE\n                                          local proof bytes to stdout, root receipt to stderr\n  proof-verify -gen N -commit SHA -range PATH:OFF:LEN -max-wire N -max-output N [-proof FILE|-] TREE\n                                          verify with trusted root, selected bytes to stdout, no store')
a=s.index('// The proof CLI');b=s.index('func (a treeArgs)',a) if 'func (a treeArgs)' in s[a:] else s.index('func (r *FileTreeReader) showXattrs',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
