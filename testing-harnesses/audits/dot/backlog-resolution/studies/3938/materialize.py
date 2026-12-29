from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();a=old.index('func runTree(args []string) {')
s=old[:a]+p.joinpath('cli.go.txt').read_text()+'\n'+old[a:]
needle='\tcmd := args[0]\n\tc, ok := treeCommands[cmd]'
assert s.count(needle)==1;s=s.replace(needle,'\tcmd := args[0]\n if cmd=="path-history"{treeFail(runTreePathHistoryCLI(args[1:]));return}\n\tc, ok := treeCommands[cmd]')
needle='  diff [-common] [-limit N] TREE[@GEN] TREE[@GEN]'
s=s.replace(needle,'  path-history -origin SHA -gen N... -path PATH... -max-events N -max-content-bytes N -max-output-bytes N TREE\n                                          selected path state over explicit first-parent generations (JSON lines)\n'+needle)
a=s.index('type ftPathHistoryFlags');b=s.index('func (r *FileTreeReader) showXattrs',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
