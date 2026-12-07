#!/usr/bin/env python3
"""Temporary untimed pack extent and proof-role census, not a policy."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) Verify(deep bool)')
b=s.index('// verifyWholeObjects feeds',a)
m=s[a:b]
for label,f in (
    ('reachability','rr, err := s.reachabilityScanOpts'),
    ('packs','s.verifyPacks(deep, &res)'),
    ('journal','s.agVerify(&res)'),
    ('whole','s.verifyWholeObjects(&rr, &res)'),
    ('representations','s.verifyRepresentationsDeep(rr, &res)'),
    ('authority','s.verifyBodiesDeep(rr, &res)'),
    ('inventory','chunkScan, serr := s.scanChunkFilesTbl(rr.tbl)'),
):
    n=m.index(f); k=m.rindex('\n',0,n)+1; indent=m[k:n]
    m=m[:k]+indent+f'lr273Mark("{label}")\n'+m[k:]
s=s[:a]+m+s[b:]
a='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}'''
b='''// Audit-only instrumentation used for phase and physical-extent accounting.
var lr273Capture func(string, int64, int64)
var lr273Role func(string)

func lr273Mark(role string) {
	if lr273Role != nil { lr273Role(role) }
}

func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		n, err := f.File.ReadAt(p, off)
		if lr273Capture != nil && n > 0 { lr273Capture(f.Name(), off, int64(n)) }
		return n, err
	}'''
assert s.count(a)==1;s=s.replace(a,b)
for fn in ("Read","WriteTo"):
    a=s.index('func (f *packFile) '+fn+'(')
    b=s.index('\nfunc ',a+1) if fn=="Read" else s.index('\n}',a)+2
    m=s[a:b]
    expr='f.File.Read(p)' if fn=="Read" else 'f.File.WriteTo(w)'
    old='return '+expr
    assert m.count(old)==1
    m=m.replace(old,f'n, err := {expr}\n\t\tif lr273Capture != nil && n > 0 {{ lr273Capture(f.Name(), -1, int64(n)) }}\n\t\treturn n, err')
    s=s[:a]+m+s[b:]
p.write_text(s)
