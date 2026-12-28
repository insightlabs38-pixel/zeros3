from pathlib import Path
import sys,difflib,subprocess
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+(d/'decision.go.part').read_text()).encode()).decode().split('\n',1)[1].lstrip()
mark='// =============================================================================\n// 16zx2. Views:'
assert mark in base
s=base.replace(mark,part+'\n\n'+mark,1)
s=s.replace('zeros3: journal: want inspect, cursor, seal, unseal or salvage','zeros3: journal: want inspect, cursor, decided-roots, read-decided, seal, unseal or salvage',1)
i=s.index('func runJournal(args []string)')
s=s[:i]+s[i:].replace('switch args[0] {\n\tcase "cursor":','switch args[0] {\n\tcase "decided-roots":\n\t\trunJournalDecided(args[1:], false)\n\tcase "read-decided":\n\t\trunJournalDecided(args[1:], true)\n\tcase "cursor":',1)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
