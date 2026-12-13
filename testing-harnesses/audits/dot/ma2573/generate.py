from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func coverPackDict(");b=s.index("\n}\n",a)+3
old=s[a:b]
new=old.replace("func coverPackDict(recs [][]byte, budget int)", "func coverPackDictOwned(recs [][]byte, budget int, scratch *coverWorkspace, reuseJoined bool)",1)
block='''	freq := make([]uint16, 1<<hbits) // records holding the d-mer (a record counts once)
	last := make([]uint16, 1<<hbits) // last record to count it, plus one
	buf := make([]byte, 0, n)'''
assert new.count(block)==1
new=new.replace(block,'''	var freq, last []uint16
	if hbits == 20 && n <= 1<<20 {
		if scratch.freq == nil {
			scratch.freq, scratch.last = make([]uint16, 1<<hbits), make([]uint16, 1<<hbits)
		} else {
			clear(scratch.freq)
			clear(scratch.last)
		}
		freq, last = scratch.freq, scratch.last
	} else {
		freq, last = make([]uint16, 1<<hbits), make([]uint16, 1<<hbits)
	}
	var buf []byte
	if reuseJoined && n <= 1<<20 {
		if cap(scratch.joined) < n {
			scratch.joined = make([]byte, 0, n)
		}
		buf = scratch.joined[:0]
	} else {
		buf = make([]byte, 0, n)
	}''')
Path(sys.argv[2]).write_text('package main\nimport "encoding/binary"\nconst packDictMaxBytes=32<<10\n'+old+'\ntype coverWorkspace struct {freq,last []uint16;joined []byte}\n'+new)
