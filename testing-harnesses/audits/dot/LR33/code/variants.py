#!/usr/bin/env python3
import pathlib, sys
src = pathlib.Path(sys.argv[1]).read_text()
mode = sys.argv[2]
assert mode in ("binary", "bound", "merge")
start = src.index("func (m *authMigrator) candidates(")
end = src.index("\nfunc (m *authMigrator) canUseDeltaBase(", start)
s = src[start:end]
a = "\tscore := make(map[int]int, len(history))"
assert s.count(a) == 1
s = s.replace(a, '''	k := m.pol.Candidates
	boundedHistory := len(history) >= 512 && k > 0 && k <= 8
	if boundedHistory {
		for i := 1; i < len(history); i++ {
			if history[i-1] >= history[i] {
				boundedHistory = false
				break
			}
		}
	}
	hint := len(history)
	if boundedHistory {
		hint = k + len(sk)*4
	}
	score := make(map[int]int, hint)''')
a = '''	// Same-key neighbours are always worth a trial: version histories are the common case.
	for _, j := range history {
		score[j] += 1
	}'''
assert s.count(a) == 1
member = '''		for j := range score {
			if _, ok := slices.BinarySearch(history, j); ok {
				score[j]++
			}
		}'''
if mode == "merge":
    member = '''		// For dense overlap, a single sweep can replace repeated searches.
		if len(score) >= len(history)/4 {
			idx := make([]int, 0, len(score))
			for j := range score {
				idx = append(idx, j)
			}
			slices.Sort(idx)
			h := 0
			for _, j := range idx {
				for h < len(history) && history[h] < j {
					h++
				}
				if h < len(history) && history[h] == j {
					score[j]++
				}
			}
		} else {
			for j := range score {
				if _, ok := slices.BinarySearch(history, j); ok {
					score[j]++
				}
			}
		}'''
cut = ''
loop = 'for p, ls := len(history)-1, 0'
if mode in ("bound", "merge"):
    # Apply membership first, then score-one upper bound before eligibility of long fallback tails.
    cut = '''		// Any unseen history-only index scores exactly one. If k known eligible
		// candidates score strictly more, their identities already decide the outcome.
		ls := 0
		for j, n := range score {
			if n > 1 && m.canUseDeltaBase(j, windowed) {
				ls++
				if ls == k {
					break
				}
			}
		}
'''
    loop = 'for p := len(history)-1'
s = s.replace(a, '''	if boundedHistory {
		// Known scores are complete after adding the exact same-key membership bonus.
''' + member + '\n' + cut + '''		// On a strict history, later positions win score-one ties. Retain at
		// most k eligible history-only rows; every omitted row has k better peers.
		''' + loop + '''; p >= 0 && ls < k; p-- {
			j := history[p]
			if _, ok := score[j]; !ok && m.canUseDeltaBase(j, windowed) {
				score[j] = 1
				ls++
			}
		}
	} else {
		for _, j := range history {
			score[j]++
		}
	}''')
pathlib.Path(sys.argv[3]).write_text(src[:start] + s + src[end:])
