"""Replace only the row-count-sized lookahead index with a bounded ring."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def once(sub,s0,s1):
    assert sub.count(s0)==1,s0
    return sub.replace(s0,s1)
i=s.index("func restoreNamespace(")
j=s.index("\n// sameRestoreEndpoint",i)
m=s[i:j]
m=once(m,"steps := make([]*restoreStep, n)","steps := restoreWindowSlots(n, width)")
m=once(m,"steps[j] = st","steps[j%len(steps)] = st")
m=once(m,"for j := 0; j < min(width, n); j++ {","for j := range steps {")
m=once(m,"for k, st := range steps {","""for k := range n {
		slot := k % len(steps)
		st := steps[slot]""")
m=once(m,"""			ahead := steps[k:]
			witness := func() error {
				return restoreWitness(ahead, k, width, func() error {""","""			var candidate *restoreStep
			if width-1 < n-k {
				// k+width-1 is the last launched slot before k retires.
				last := slot - 1
				if last < 0 {
					last = len(steps) - 1
				}
				candidate = steps[last]
			}
			witness := func() error {
				return restoreWitness(candidate, k, func() error {""")
m=once(m,"""		steps[k] = nil
		if j := k + width; j < n {
			launch(j, k+1)
		}""","""		steps[slot] = nil
		if width < n-k {
			launch(k+width, k+1)
		}""")
m += """
func restoreWindowSlots(n, width int) []*restoreStep {
	return make([]*restoreStep, min(n, width))
}

"""
s=s[:i]+m+s[j:]
s=once(s,"""// readable after entry k-1 finished. ahead are the steps from k on; the one entry k-1's completion
// launched (k-1+width) was described after it.""","""// readable after entry k-1 finished. w is the (possibly missing) step launched by k-1's completion;
// when present this step described the snapshot after the earlier entry finished.""")
s=once(s,"""func restoreWitness(ahead []*restoreStep, k, width int, again func() error) error {
	if i := width - 1; i < len(ahead) && ahead[i] != nil && ahead[i].issued >= k {
		w := ahead[i]""","""func restoreWitness(w *restoreStep, k int, again func() error) error {
	if w != nil && w.issued >= k {""")
b.write_text(s)
