#!/usr/bin/env python3
"""Reuse structured CAS size while keeping compatibility checks and read path."""
from pathlib import Path
from sys import argv
p, out, fixture = map(Path, argv[1:])
s = p.read_text()
j = s.index('func repReadObject(')
k = s.index('// repScanIndex', j)
orig = s[j:k]
m = '\tif size < 0 || (declared >= 0 && size != declared) {'
assert orig.count(m) == 1
s = s[:j] + orig.replace(m, '''	return repReadObjectSized(src, id, declared, max, size)
}

// repReadObjectSized accepts the size from the immediately preceding stat;
// the CAS identity and all length and digest checks are unchanged.
func repReadObjectSized(src repSource, id [32]byte, declared, max, size int64) ([]byte, error) {
''' + m) + s[k:]
j = s.index('func (c *repCall) get(')
k = s.index('// getExact', j)
orig = s[j:k]
m = '}\n\n'
declare = orig[:orig.index('\treturn repReadObject(')].replace(
    'func (c *repCall) get(id [32]byte) ([]byte, error) {','func (c *repCall) declaredSize(id [32]byte) int64 {') + '\treturn decl\n}\n\n'
get = '''func (c *repCall) get(id [32]byte) ([]byte, error) {
	return repReadObject(c.env.Src, id, c.declaredSize(id), c.env.Limits.norm().MaxWhole)
}

'''
s = s[:j] + get + declare + s[k:]
j = s.index('func (c *repCall) structuredGet(')
k = s.index('// The lab Bundle', j)
orig = s[j:k]
assert orig.count('return c.get(id)') == 1
s = s[:j] + orig.replace('return c.get(id)',
    'return repReadObjectSized(c.env.Src, id, c.declaredSize(id), c.env.Limits.norm().MaxWhole, n)') + s[k:]
out.write_text(s)
fixture.write_text('package main\n'+orig.replace('structuredGet(', 'ma4272StockStructuredGet('))
