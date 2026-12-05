#!/usr/bin/env python3
"""Avoid the measured dense crossover by gating on a contribution upper bound."""
from pathlib import Path
import sys
src = Path(sys.argv[1]).read_text()
start = src.index("func (m *authMigrator) candidates(")
end = src.index("\nfunc (m *authMigrator) canUseDeltaBase(", start)
s = src[start:end]
a = s.index("\tk := m.pol.Candidates")
b = s.index("\tif q := m.pol.similarity")
c = s.index("\tif boundedHistory {\n\t\t// Known scores", b)
known = s[b:c]
assert known.count("extra, err := m.indexedCandidates") == 1
known = known.replace("extra, err := m.indexedCandidates", "rows, err := m.indexedCandidates")
known = known.replace('''			m.rep.SimilarityMatches += len(extra)
			for j, n := range extra {
				score[j] += n
			}''','''			m.rep.SimilarityMatches += len(rows)
			extra = rows''')
s = s[:a] + '\tvar extra map[int]int\n' + known + '''	k := m.pol.Candidates
	boundedHistory := len(history) >= 512 && k > 0 && k <= 8
	hint := len(history)
	if boundedHistory {
		// Count possible unique score-map positions, without touching the posts.
		// Saturate at the quarter-history budget; dense queries keep stock ranking.
		budget := len(history)/4
		upper := len(extra)
		for _, f := range sk {
			if upper > budget {
				break
			}
			n := len(m.index[f])
			if n > budget-upper {
				upper = budget+1
				break
			}
			upper += n
		}
		boundedHistory = upper <= budget
		if boundedHistory {
			for i := 1; i < len(history); i++ {
				if history[i-1] >= history[i] {
					boundedHistory = false
					break
				}
			}
		}
		if boundedHistory {
			hint = k+min(upper, len(sk)*4)
		}
	}
	score := make(map[int]int, hint)
	for _, f := range sk {
		for _, j := range m.index[f] {
			score[j]++
		}
	}
	for j, n := range extra {
		score[j] += n
	}
''' + s[c:]
Path(sys.argv[2]).write_text(src[:start] + s + src[end:])
