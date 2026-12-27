import sys
from pathlib import Path
src=Path(sys.argv[1]).read_text()
plan=src[src.index('func planArchive('):src.index('// snapshots plans the snapshots')]
writer=src[src.index('func writeArchive('):src.index('// archiveWriter writes the members')]
plan=plan.replace('func planArchive(', 'func planArchiveMedia2423(',1).replace('pinned func())','pinned func(), membership map[[32]byte]uint64)',1)
plan=plan.replace('p.number()','''p.number()
	if membership != nil {
		slices.SortStableFunc(p.data,func(a,b archiveRec)int{
			ma,mb:=membership[a.sum],membership[b.sum]
			return cmp.Compare(ma,mb)
		})
		for i,r:=range p.data { p.num[r.sum]=int64(i) }
	}''',1)
writer=writer.replace('func writeArchive(', 'func writeArchiveMedia2423(',1).replace('opt archiveOptions)', 'opt archiveOptions, membership map[[32]byte]uint64)',1).replace('planArchive(s, bases, roots, false, opt.codec, workers, hold, baseHold, opt.pinned)','planArchiveMedia2423(s, bases, roots, false, opt.codec, workers, hold, baseHold, opt.pinned,membership)',1)
Path(sys.argv[2]).write_text('package main\nimport ("cmp";"crypto/sha256";"encoding/hex";"encoding/json";"errors";"fmt";"io";"runtime";"slices";"strings")\n'+plan+writer)
