from pathlib import Path
import re
import sys
owner=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2])
def exact_fn(signature):
    start=owner.index(signature)
    end=owner.index("\n}\n",start)+3
    return owner[start:end]
old=exact_fn('func (e *rgEval) projectedPackBytes(')
split=exact_fn('func planPackBatches(')
new=old
a='''	if batchAlready > 0 || storedAlready > 0 {
		doneAlready += round(packedCost + storedAlready + packHeaderSize + packFooterSize)
	}
	if batchLoose > 0 {
		doneLoose += round(looseTail + storedLoose + packHeaderSize + packFooterSize)'''
b='''	if batchAlready > 0 || storedAlready > 0 {
        if batchAlready > 0 && rawAlready >= defaultPackTargetBytes/packMinFraction {
            doneAlready += round(packedCost + packHeaderSize + packFooterSize)
            doneAlready += round(storedAlready + packHeaderSize + packFooterSize)
        } else {
		    doneAlready += round(packedCost + storedAlready + packHeaderSize + packFooterSize)
        }
	}
	if batchLoose > 0 {
        if rawLoose >= target/packMinFraction {
            doneLoose += round(looseTail + packHeaderSize + packFooterSize)
            doneLoose += round(storedLoose + packHeaderSize + packFooterSize)
        } else {
		    doneLoose += round(looseTail + storedLoose + packHeaderSize + packFooterSize)
        }'''
assert new.count(a)==1
new=new.replace(a,b)
old=old.replace('projectedPackBytes(', 'stockProjected(',1)
h="""package forecast
type compactCandidate struct { size int64; slot int32 }
type policy struct {PackSmall bool;MigrationWeight float64}
type rgGraph struct {
 block int64
 layoutOrder []int32
 clen,cprice []int64
 cpacked []bool
 pol policy
}
type rgEval struct {
 g *rgGraph
 ref []int
 meta int64
 layoutValid bool
 layoutBytes,layoutWrite int64
}
"""
for key in ('packHeaderSize','packRecordHeaderSize','packFooterSize','packMinFraction','defaultPackTargetBytes'):
    m=re.search(r'^\s*'+key+r'\s*=\s*([^\n/]+)',owner,re.M)
    assert m,key
    h+=f"const {key}={m[1].strip()}\n"
out.write_text(h+'\n'+split+'\n'+old+'\n'+new)
