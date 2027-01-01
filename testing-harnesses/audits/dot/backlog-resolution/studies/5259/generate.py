from pathlib import Path
import sys,subprocess,re
src=Path(sys.argv[1]);base=src.read_text()
core=Path('studies/5256/reader.go').read_text().split('type n5Meta struct',1)[1];core='type n5Meta struct'+core
a=core.index('type n5Disk string');b=core.index('type n5ReadBudget',a);core=core[:a]+core[b:]
a=core.index('\tcase "xz", "zstd":');b=core.index('\tdefault:',a)
core=core[:a]+'''\tcase "xz":
        return n5XZDecode(p,want)
    case "zstd":
        n,e:=imgZstdFrame(p);if e!=nil||n!=len(p){return nil,errors.New("N5 zstd frame")}
        return pqUnzstdCheck(p,int(want),nil,true)
'''+core[b:]
core=core.replace('var _ = fmt.Sprintf','')
core=core.replace('if rank < 1 ||','if lo==nil&&hi==nil {lo=make([]int64,rank);hi=append([]int64(nil),m.Dimensions...)}\n if rank < 1 ||')
core=core.replace('type n5Receipt struct{ Encoded, Decoded, Chunks, Missing int64 }','type n5Receipt struct{ Metadata, Encoded, Decoded, Chunks, Missing int64 }')
core=core.replace('budget.Input -= int64(len(raw))','receipt.Metadata=int64(len(raw));budget.Input -= receipt.Metadata')
# Early explicitly empty geometry is legal even with a large other dimension.
core=core.replace('n, e := n5Product(shape, budget.Output/w)','if slices.Contains(shape,int64(0)){return m,[]byte{},receipt,nil}\n n, e := n5Product(shape, budget.Output/w)')
frame=Path('studies/5257/frame.go').read_text().split('var xzBad',1)[1];frame='var xzBad'+frame
append=Path('studies/5259/native-glue.inc').read_text()
for name in ['compress/zlib','hash/crc64']:
 if '"'+name+'"' not in base:base=base.replace('import (','import (\n "'+name+'"',1)
old='func runTree(args []string) {';assert base.count(old)==1;base=base.replace(old,old+'\n if len(args)>0&&args[0]=="n5-read"{runN5Read(args[1:]);return}\n')
usage='  check TREE | digest TREE\n';assert base.count(usage)==1;base=base.replace(usage,usage+'  n5-read TREE [PATH] [-from a,b,... -to a,b,...] [-receipt]  offline pinned numeric N5 selection\n')
code=core+'\n'+frame+'\n'+append
Path('studies/5259/native.inc').write_text(code)
dest=Path(sys.argv[2]);dest.write_text(base+'\n'+code)
