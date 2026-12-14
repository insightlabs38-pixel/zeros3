from pathlib import Path
import sys
owner,exp,out,ref=map(Path,sys.argv[1:])
a=owner.read_text();s=exp.read_text()
begin=a.index('type xdDictIndex struct')
typed=a[begin:a.index('func xdGram(',begin)].replace("xdDictIndex","ma3064StockIndex")
begin=a.index('func xdBuildDictIndex(')
builder=a[begin:a.index('type xdBlockKey',begin)].replace("xdBuildDictIndex","ma3064StockBuild").replace("xdDictIndex","ma3064StockIndex")
begin=a.index('func (x *xdDictIndex) need(')
need=a[begin:a.index('func (x *xdDictIndex) blocks',begin)].replace("xdDictIndex","ma3064StockIndex")
ref.write_text("package main\n\n"+typed+builder+need)
def edit(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
edit("var ma3054DropCommon, ma3054LazyFilter bool\n\n","")
edit("pos        map[uint64][]uint32 // base<<28 | offset; nil when common\n\tcommon     map[uint64]bool","pos        map[uint64][]uint32 // base<<28 | offset; common grams are omitted")
edit('''	if !ma3054DropCommon {
		x.common = map[uint64]bool{}
	}
	var filter []uint64
	if !ma3054LazyFilter {
		filter = make([]uint64, 1<<18)
	}''','''	var filter []uint64''')
edit("if !ok || (!ma3054DropCommon && x.common[g]) {","if !ok {")
edit('''				if ma3054DropCommon {
					delete(x.pos, g)
				} else {
					x.common[g], x.pos[g] = true, nil
				}''','''				delete(x.pos, g)''')
edit(" || (!ma3054DropCommon && x.common[g]) ||"," ||")
assert "ma3054" not in s
out.write_text(s)
