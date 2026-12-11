from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
base=p.parent/'ma1324'
x=(base/'src/ma1324_test.go').read_text()
x=x.replace('TestMA1324DurableProjection','TestMA1331CurrentRootHoldout').replace('ma1324Apply','ma1331Apply')
x=x.replace('{"production", 768, 46, pruneFrameTargetBytes}', '{"curl-wide", 1024, 6, pruneFrameTargetBytes}').replace('{"wide-key-control", 1536, 4, pruneFrameTargetBytes}','{"short-control", 24, 6, pruneFrameTargetBytes}')
needle='\t\t\troot, s := pruneFixture'
assert x.count(needle)==1
x=x.replace(needle,'\t\t\tif lane.name=="curl-wide" {keys=ma1331Names(t,lane.keys)}\n'+needle)
p1=x.index('import (')
x=x[:p1]+x[p1:].replace('"crypto/sha256"','"crypto/sha256"\n"archive/tar"\n"compress/gzip"\n"io"',1)
n=(p.parent/'ma1319/src/ma1319_test.go').read_text()
a=n.index('func ma1319Names('); b=n.index('func ma1319Mixed(',a)
x+='\n'+n[a:b].replace('ma1319Names','ma1331Names')
(p/'src/ma1331_test.go').write_text(x)
c=(base/'src/ma1324_trial_test.go').read_text()
c=c.replace('ma1324','ma1331').replace('ma1323PlanHistoryRemoval','ma1328PlanHistoryRemoval')
(p/'src/ma1331_trial_test.go').write_text(c)
