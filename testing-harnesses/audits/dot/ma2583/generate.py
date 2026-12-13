from pathlib import Path
import sys
original, candidate=map(lambda p:Path(p).read_text(),sys.argv[1:3])
a=original.index("func runDirSyncWindow(");b=original.index("\n}\n",a)+3
test=original[a:b].replace("func runDirSyncWindow(","func ma2583OriginalWindow(",1)
marker="func runDirSyncWindow(w *dirSyncWindow, caps bulkCaps, previous map[string]bool) map[string]bool {"
assert candidate.count(marker)==1
candidate=candidate.replace(marker,marker+'''
	if ma2583UseStock.Load() {
		return ma2583OriginalWindow(w,caps,previous)
	}
''')
Path(sys.argv[3]).write_text(candidate)
Path(sys.argv[4]).write_text('package main\nimport("context";"encoding/binary";"crypto/sha256";"fmt";"os";"cmp";"errors";"encoding/json";"net/http";"sync";"sync/atomic")\nvar ma2583UseStock atomic.Bool\n'+test)
