from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('LR337','LR338').replace('lr337','lr338').replace('337','338')
a='if mode != "stock" && mode != "layout" && mode != "replan" {'
assert s.count(a)==1
s=s.replace(a,'if mode != "replan" && mode != "read" && mode != "survivor" && mode != "both" {')
s=s.replace('agWanted = mode == "replan"','agWanted = true')
a='pol.Profile, pol.MaxDepth, pol.MaxBases, pol.Candidates, pol.MinSaving = "archive", 4, 4, 8, 0.02'
assert s.count(a)==1
s=s.replace(a,a+'''
    if mode=="read"||mode=="both" {pol.ReadWeight,pol.WholeWeight=20,1}
    if mode=="survivor"||mode=="both" {pol.SurvivorWeight,pol.SurvivorKeep=1,0}
''')
a='rep, e := s.AuthorityOptimize(t.Context(), pol)'
assert s.count(a)==1
s=s.replace(a,'startOpt:=time.Now();'+a+'\noptNS:=time.Since(startOpt).Nanoseconds()')
s=s.replace('mode=%s keys=%d','mode=%s optimize_ns=%d keys=%d')
s=s.replace('mode, len(keys), versions, delta, selected','mode, optNS, len(keys), versions, delta, selected')
Path(argv[2]).write_text(s)
