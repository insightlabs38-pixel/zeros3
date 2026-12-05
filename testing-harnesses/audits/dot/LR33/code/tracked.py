#!/usr/bin/env python3
"""Generate optional append-validated control from the score-bound ablation."""
from pathlib import Path
import sys
src = Path(sys.argv[1]).read_text()
def swap(old, new):
    global src
    assert src.count(old) == 1, old
    src = src.replace(old, new)
swap("\tbyKey        map[string][]int // bucket/key -> admitted-or-eligible base indexes", """	byKey        map[string][]int // bucket/key -> admitted-or-eligible base indexes
	historyOrdered bool // true only for a fresh planner with monotonic append-validated bins""")
swap("""	m.rep.StorageCostModel = "recompressed"
	if pol.PriceCurrentStorage {""", """	m.historyOrdered = true
	m.rep.StorageCostModel = "recompressed"
	if pol.PriceCurrentStorage {""")
swap("\tm.byKey[k] = append(m.byKey[k], i)", """	history := m.byKey[k]
	if m.historyOrdered && len(history) != 0 && history[len(history)-1] >= i {
		// Do not assert order again once any history failed the invariant.
		m.historyOrdered = false
	}
	m.byKey[k] = append(history, i)""")
import re
src,n = re.subn(r"(\t+)if boundedHistory \{(\n\t+for i := 1; i < len\(history\); i\+\+ \{)", r"\1if boundedHistory && !m.historyOrdered {\2", src)
assert n == 1
Path(sys.argv[2]).write_text(src)
