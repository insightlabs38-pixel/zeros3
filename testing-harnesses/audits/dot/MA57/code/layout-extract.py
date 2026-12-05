#!/usr/bin/env python3
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
begin=s.index("func (e *rgEval) projectedPackBytes()")
end=s.index("func (e *rgEval) retainedBytes()",begin)
const=[]
for k in ["packRecordHeaderSize","defaultPackTargetBytes","packHeaderSize","packFooterSize","packMinFraction"]:
    v=re.findall(r"(?m)^\s*"+k+r"\s*=\s*([^\n/]+)",s)
    assert len(v)==1,(k,v)
    const.append(k+" = "+v[0].strip())
prefix="""package main
type OptimizePolicy struct { PackSmall bool; MigrationWeight float64 }
type rgGraph struct {
 block int64
 layoutOrder []int32
 cpacked []bool
 clen,cprice []int64
 pol OptimizePolicy
}
type rgEval struct {
 g *rgGraph
 layoutValid bool
 layoutBytes,layoutWrite,meta int64
 ref []int32
}
const (\n"""
Path(sys.argv[2]).write_text(prefix+"\n".join(const)+"\n)\n"+s[begin:end])
