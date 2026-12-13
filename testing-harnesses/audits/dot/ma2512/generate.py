from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
left=s.index("func runDirSyncWindow(")
right=s.index("func printDirSyncSummary(",left)
a,b,c=s[:left],s[left:right],s[right:]
def repl(old,new):
    global b
    assert b.count(old)==1,(old[:100],b.count(old))
    b=b.replace(old,new,1)
repl('''func runDirSyncWindow(w *dirSyncWindow, caps bulkCaps, previous map[string]bool) map[string]bool {
''','''func runDirSyncWindow(w *dirSyncWindow, caps bulkCaps, previous map[string]bool) map[string]bool {
	return runDirSyncWindowOwnerHints(w, caps, previous, true)
}

func runDirSyncWindowOwnerHints(w *dirSyncWindow, caps bulkCaps, previous map[string]bool, useOwnerHints bool) map[string]bool {
''')
repl('''	var want []syncChunkDescriptor
	queued := make(map[string]bool)
	for _, job := range live {''','''	var want []syncChunkDescriptor
	var owners []uint16 // one source index, aligned with want, not a second digest map
	index := useOwnerHints && len(live) >= 32 && len(live) <= maxNativeBatchObjects
	queued := make(map[string]bool)
	for i, job := range live {''')
repl('''				want = append(want, d)
''','''				want = append(want, d)
				if index {
					owners = append(owners, uint16(i))
				}
''')
repl('''	var items []transferWork
	for _, batch := range planBulkBatches(want, bulkPolicyFor(caps)) {
''','''	var items []transferWork
	batchStart := 0
	for _, batch := range planBulkBatches(want, bulkPolicyFor(caps)) {
		var batchOwners []uint16
		if index {
			// The batch planner returns consecutive slices of want in order.
			batchOwners = owners[batchStart:batchStart+len(batch)]
			batchStart += len(batch)
		}
''')
repl('''			for _, d := range batch {''','''			for i, d := range batch {''')
repl('''				placed := false
				for _, job := range live {''','''				placed := false
				start := 0
				if batchOwners != nil {
					start = int(batchOwners[i])
				}
				for _, job := range live[start:] {''')
q.write_text(a+b+c)
