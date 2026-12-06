"""Observe exact native CLR layout codes without editing the selected engine."""
from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index('func repCLEncodeAt('); body=s[a:]
for marker,replacement in [
  ('case repCLLRVA:\n\t\t\t\tvar code uint64','case repCLLRVA:\n\t\t\t\tvar code uint64\n                var observedPred uint32'),
  ('pred, e := repCLbodyPredAt(f, layoutSource, rvaPrevEnd)\n','pred, e := repCLbodyPredAt(f, layoutSource, rvaPrevEnd)\n                    observedPred=pred\n'),
  ('\t\t\t\tv = code\n','\t\t\t\tv = code\n                if hook71!=nil { hook71(s,c.IDs[repCLTMethodDef][s.Row-1],observedPred,code,bi) }\n'),
]:
    if body.count(marker)!=1:raise ValueError((marker,body.count(marker)))
    body=body.replace(marker,replacement)
q.write_text(s[:a]+body)
