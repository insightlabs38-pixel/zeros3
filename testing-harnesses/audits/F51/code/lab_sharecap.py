#!/usr/bin/env python3
"""F51 LAB-ONLY arm "cap" (never a patch): rewrite a candidate zeros3.go so that, with F51_SHARECAP set, an owner
holding ceil(slots/owners present) or more waits even with a free slot, and a release skips such owners.
usage: lab_sharecap.py zeros3.go  (edits in place; build a separate binary from it, then restore the file)"""
import sys
p = sys.argv[1]; s = open(p).read()
a = '''	g.mu.Lock()
	if g.active < g.n && len(g.queue) == 0 {'''
b = '''	g.mu.Lock()
	if g.active < g.n && len(g.queue) == 0 && (os.Getenv("F51_SHARECAP") == "" || g.underShare(owner)) {'''
assert s.count(a) == 1; s = s.replace(a, b)
a = '''	next, best := "", -1
	for o, q := range g.queue {
		h := g.held[o]'''
b = a + '''
		if os.Getenv("F51_SHARECAP") != "" && !g.underShare(o) {
			continue
		}'''
assert s.count(a) == 1; s = s.replace(a, b)
a = '''// release returns owner's slot'''
b = '''func (g *slotGate) underShare(owner string) bool {
	k := len(g.held)
	if _, ok := g.held[owner]; !ok {
		k++
	}
	for o := range g.queue {
		if _, ok := g.held[o]; !ok && o != owner {
			k++
		}
	}
	return g.held[owner] < max(1, (g.n+k-1)/k)
}

''' + a
assert s.count(a) == 1; s = s.replace(a, b)
open(p, 'w').write(s)
