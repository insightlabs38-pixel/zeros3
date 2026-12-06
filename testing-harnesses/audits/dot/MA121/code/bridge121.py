#!/usr/bin/env python3
import pathlib,sys
out=pathlib.Path(sys.argv[1]); n='count' in sys.argv[2].split(',')
mark='marks, refs := repCLderiveMarksCountAt(c)' if n else 'marks := repCLderiveMarksAt(c); refs := 0'
count='repCLcountCompactSlotsAt(c.F, refs, bodies)' if n else 'repCLcountCompactSlotsAt(c.F, d, c.blob, c.Blobs, marks, bodies)'
out.write_text('''package main
func marked121(c *repCLCtx) ([]byte,int) {
	'''+mark+'''
	return marks,refs
}
func counted121(c *repCLCtx, d *repCLclrSource, marks []byte, refs int,bodies []repCLBodyInfo)(int,error) {
	return '''+count+'''
}
''')
