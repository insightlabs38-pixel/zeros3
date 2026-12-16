#!/usr/bin/env python3
"""Copy the stock decoder for differential tests and splice the opaque-range candidate."""
from pathlib import Path
from sys import argv
src, out, test = map(Path, argv[1:])
s = src.read_text()
a = s.index('func repPQdecodeRange(')
z = s.index('// repPQreplayTokens bounds', a)
old = s[a:z]
p = '\t\tb, err := d.seg(si)\n'
assert old.count(p) == 1
c = '''		// The opaque payload is already authenticated by the normal getter. A
		// nonempty range wholly in one half need not concatenate the page.
		if s.Kind == repPQSegOpaque && a < z {
			h := int64(len(s.Hdr))
			if (z <= h || a >= h) && s.Total == h+int64(s.Page.Comp) {
				payload, err := d.fetch(s.Member, int64(s.Page.Comp))
				if err != nil {
					return d.stats, err
				}
				part := s.Hdr
				if a >= h {
					part, a, z = payload, a-h, z-h
				}
				if _, err := w.Write(part[a:z]); err != nil {
					return d.stats, err
				}
				continue
			}
		}
'''
out.write_text(s[:a] + old.replace(p,c+p) + s[z:])
test.write_text('package main\nimport ("io"; "bytes")\n'+old.replace('func repPQdecodeRange(', 'func ma4270Stock('))
