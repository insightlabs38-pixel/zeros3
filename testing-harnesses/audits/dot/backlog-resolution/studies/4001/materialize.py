from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
a=old.index('func runTree(args []string) {')
part=subprocess.check_output(['gofmt'],input=('package main\n'+p.joinpath('cli.go.txt').read_text()).encode()).decode().split('package main\n',1)[1]
s=old[:a]+part.strip('\n')+'\n\n'+old[a:]
needle='\tcmd := args[0]\n\tc, ok := treeCommands[cmd]'
assert s.count(needle)==1
s=s.replace(needle,'\tcmd := args[0]\n\tif cmd == "held-root-plan" { treeFail(runTreeHeldPlanCLI(args[1:])); return }\n\tc, ok := treeCommands[cmd]')
a=s.index('func runTree(args []string) {');b=s.index('func (a *treeArgs) tracks',a)
part=subprocess.check_output(['gofmt'],input=('package main\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
s=s[:a]+part.strip('\n')+'\n\n'+s[b:]
needle='  diff [-common] [-limit N] TREE[@GEN] TREE[@GEN]'
assert s.count(needle)==1
s=s.replace(needle,'  held-root-plan -request FILE|- -max-request-bytes N -max-output-bytes N [-max-output-chunks N]\n                                          explicit offline named closure complement for pinned target/held roots\n'+needle)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
