from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
left=s.index("func runNativeReplWindow(")
right=s.index("func printNsReplicateSummary(",left)
a,b,c=s[:left],s[left:right],s[right:]
i=b.index('\twant, missing :=')
j=b.index('\tfailures := w.failures')
b=b[:i]+'''	want, missing := w.want, w.missing
	if len(previous) != 0 {
		for i, chunk := range want {
			if !previous[chunk.SHA256] {
				continue
			}
			// No allocation when the previous window is disjoint. At the
			// first intersection copy the intact prefix then filter the tail.
			filtered := make([]syncChunkDescriptor, 0, len(want)-1)
			filtered = append(filtered, want[:i]...)
			missing = make(map[string]bool, len(want)-1)
			for _, kept := range filtered {
				missing[kept.SHA256] = true
			}
			for _, tail := range want[i+1:] {
				if !previous[tail.SHA256] {
					filtered = append(filtered, tail)
					missing[tail.SHA256] = true
				}
			}
			want = filtered
			break
		}
	}
'''+b[j:]
old='''	delivered := make(map[string]bool, len(want))
	for _, chunk := range want {
		delivered[chunk.SHA256] = true
	}
'''
assert b.count(old)==1
b=b.replace(old,'''	// The planner deduplicates want and records the same keys in missing.
	// Transfer success makes that exact membership the delivered set. Both
	// this window's accounting and the next window read it without mutation.
	delivered := missing
''',1)
q.write_text(a+b+c)
