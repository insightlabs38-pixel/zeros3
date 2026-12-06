#!/usr/bin/env python3
import sys
from pathlib import Path

src = Path(sys.argv[1]).read_text()
mode = sys.argv[2]
assert mode in {'base','scratch','nil','construct','score','combined'}
def replace(in_, a, b):
    assert in_.count(a) == 1, a
    return in_.replace(a, b)
def block(start, end):
    a = src.index(start)
    b = src.index(end, a)
    return src[a:b]

old = s = block('func selectNativeDict(', '\n// ')
if mode in {'scratch','combined'}:
    s = replace(s, 'if out, ok := e.encodeBlock(nil, blk, len(blk)-1); ok {',
                   'if out, ok := e.encodeBlock(e.rc.out[:0], blk, len(blk)-1); ok {')
if mode in {'nil','combined'}:
    s = replace(s, 'for i, d := range cands {\n\t\twg.Go',
                   'for i, d := range cands {\n\t\tif i != 0 && d == nil {\n\t\t\tcontinue // only the first slot prices the no-dictionary baseline\n\t\t}\n\t\twg.Go')
if mode in {'construct','combined'}:
    s = replace(s, 'cands := []*packDict{nil, newNativeDict(legacyNativeDict(batch, read), batch)}',
                   'var constructor *lzrcEncoder\n\tcands := []*packDict{nil, newNativeDictWith(legacyNativeDict(batch, read), batch, &constructor)}')
    s = replace(s, 'newNativeDict(full[len(full)-size:], batch)',
                   'newNativeDictWith(full[len(full)-size:], batch, &constructor)')
if mode in {'score','combined'}:
    s = replace(s, 'cost := func(d *packDict) (c int64) {\n\t\te := newLZRCEncoder()\n\t\tif d != nil {',
'''// Initial and COVER trials run in separate waves. Transfer idle
	// workspaces through this local pool without sharing an active encoder.
	pool := make(chan *lzrcEncoder, max(2, min(maintWorkers(), 4)))
	cost := func(d *packDict) (c int64) {
		var e *lzrcEncoder
		select {
		case e = <-pool:
		default:
			e = newLZRCEncoder()
		}
		defer func() {
			select {
			case pool <- e:
			default:
			}
		}()
		if d != nil {''')
    s = replace(s, 'e.setDict(d.data, d.model)\n\t\t}', 'e.setDict(d.data, d.model)\n\t\t} else {\n\t\t\te.setDict(nil, nil)\n\t\t}')
a = src.replace(old,s)
if mode in {'construct','combined'}:
    old = s = block('func newNativeDict(data ', '\n// legacyNativeDict')
    s = replace(s, 'if len(data) < 1<<10 {',
'''var e *lzrcEncoder
	return newNativeDictWith(data, batch, &e)
}

func newNativeDictWith(data []byte, batch []compactCandidate, e **lzrcEncoder) *packDict {
	if len(data) < 1<<10 {''')
    s = replace(s, 'stream, ok := newLZRCEncoder().encodeBlock(nil, data, len(data)-1)',
'''if *e == nil {
		*e = newLZRCEncoder()
	}
	// Nil dst gives each candidate an independent returned stream.
	stream, ok := (*e).encodeBlock(nil, data, len(data)-1)''')
    a = replace(a,old,s)

if len(sys.argv) > 3 and sys.argv[3] == 'study':
    select = a[a.index('func selectNativeDict('):a.index('\n// ',a.index('func selectNativeDict('))]
    select = replace(select, 'func selectNativeDict(', 'func trial'+mode+'155(')
    select = replace(select, 'maxDict int) *packDict {', 'maxDict int, scores *[]int64) *packDict {')
    select = replace(select, 'var best *packDict', 'if scores != nil { *scores = costs }; var best *packDict')
    # Normalize unused nil slot: only baseline and actual candidates are priced.
    select = replace(select, 'if d == nil {\n\t\t\tcontinue\n\t\t}\n\t\tnet', 'if d == nil {\n\t\t\tif i != 0 && scores != nil { costs[i] = 0 }; continue\n\t\t}\n\t\tnet')
    if mode == 'construct':
        off = a.index('func newNativeDictWith(')
        select += '\n'+a[off:a.index('\n// legacyNativeDict',off)]
    print(select)
else:
    sys.stdout.write(a)
