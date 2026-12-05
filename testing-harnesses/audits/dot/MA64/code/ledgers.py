import hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:4]
out=Path(out)
root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(name):
 return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+name]).rstrip(b"\n")+b"\n"
def add(name,rows):
 (out/name).write_bytes(old(name)+''.join("\t".join(map(str,x))+"\n" for x in rows).encode())
add("FINDINGS.tsv",[
 ("MA64-001",pin,"encodeCandSet; decodeCandSet","Translate SHA vectors directly","LOW","allocation","existing row shape and every position preserved","128 shortlist encode 145 to 16 allocations; decode 267 to 138","four kernel ranks and three paired native fixtures; no whole speed claim","MA64/raw/cache-pairs.tsv","high wire/exactness","PROMISING_NEEDS_VALIDATION","compare independent patch and live whole-warm elapsed"),
 ("MA64-002",pin,"rgPR.layout","Bound preallocation of decoded layout rows","LOW","allocation","validated counts; old behavior beyond bounded presize","2048 layout 269336 to 94560 B and 49 to 6 allocations","strong micro allocation; only selected composition tested natively","MA64/raw/wire-pairs.tsv","high tested path","PROMISING_NEEDS_VALIDATION","independent timing on large applied cases"),
 ("MA64-003",pin,"rgFeatEntry.encode; cachedFeatures; rgBuild","Fixed-width high-entropy hashes in disposable schema Q","LOW","storage","new entry kind/key and subversion; F still readable as separate wire","1665 of 1665 records smaller, 10.3 to 11.6 percent encoded; native total cache about 3 percent less","three native paired families and fourth captured holdout; no authority bytes","MA64/raw/fixed-pairs.tsv","high tested shapes","PROMISING_NEEDS_VALIDATION","native tight-budget F/Q migration and compose with grouping"),
 ("MA64-004",pin,"rgFeatEntry.encode","Bounded one-pass feature allocation versus exact two-pass","LOW","allocation","legacy bytes remain exact; explicit upper estimate","upper 18 to 33 percent faster across captured encoding kernels, cumulative alloc down 56 to 67 percent","standalone loop over native captures; no whole timing","MA64/raw/realfeat-pairs.tsv","high for captures","PROTOTYPE_ONLY","measure whole cold engine and use spill-pressure control"),
 ("MA64-005",pin,"rgGraph.estKey","Append exact fixed-width keys via short stack scratch","LOW","allocation","same tuple bytes and ordering","2 bases 352 to 80 B; negligible empty time regression","isolated only; no native whole claim","MA64/raw/estkey-pairs.tsv","high for key","PROTOTYPE_ONLY","check modeled candidate frequency on larger native graph"),
])
defs=[
 ("001","ids-encode","independent direct shortlist writers","PROMISING_NEEDS_VALIDATION","time independent path on live pin"),
 ("001","ids-decode","independent direct shortlist readers","PROMISING_NEEDS_VALIDATION","time independent path on live pin"),
 ("002","layout","bounded layout slice preallocation","PROMISING_NEEDS_VALIDATION","independent live path and very wide alternatives"),
 ("001+002","selected","same-format combined shortlist and layout; allocation-only candidate","REGRESSION","paired native warm elapsed 10 to 12 percent slower in isolated follow-up; do not select as default; validate independent paths"),
 ("003","fixed-native","disposable F-to-Q schema experiment only","PROMISING_NEEDS_VALIDATION","real F+Q under tight cache and compact grouping"),
 ("004","feature-hint","legacy F encode lower sizing hint","PROTOTYPE_ONLY","bounded upper was stronger in captures"),
 ("004","feature-exact","legacy F encode exact two-pass sizing","PROTOTYPE_ONLY","time/GC and upper-hint comparison on full cold graph"),
 ("004","feature-upper","legacy F encode one-pass conservative upper","PROTOTYPE_ONLY","full cold graph and admission policy"),
 ("005","estimate-key","byte-identical estimate tuples with short stack","PROTOTYPE_ONLY","native estimate key call frequency"),
]
add("PATCH_INDEX.tsv",[("MA64-"+i,pin,"MA64/patches/"+p+".patch",hashlib.sha256((out/"MA64"/"patches"/(p+".patch")).read_bytes()).hexdigest(),s,"MA64/REPRODUCE.md",st,gate) for i,p,s,st,gate in defs])
finger=(out/"MA64"/"raw"/"scope.sha256").read_text().split()[0]
add("COVERAGE.tsv",[("MA64",pin,"zeros3.go",94290,94848,"rgPW/rgPR planner-cache codecs .. decodeOptions",finger,"REVIEWED","MA64-001..MA64-005",pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA64-IDEA-01: Combine feature framing and immutable cache groups only after independent accounting
Fixed-width identities save 10 to 12 percent encoded but about 3 percent whole loose-cache blocks. LR40's packed blocks attack a different layer, with framing and alignment interactions. Compare whole allocated bytes against both changes alone, including cleaner bookkeeping and warm hits. Do not add effect sizes.

### MA64-IDEA-02: Measure disposable cache transition
Q intentionally does not interpret F payloads. A patch deploy changes executable fingerprint anyway, but the old entries can temporarily occupy the quota. Warm only from the same binary, and test near-cap steady state and repeated-version transition separately.

### MA64-IDEA-03: Size-only delta-shell marshaling
Option estimator may allocate a complete placeholder authority record to price metadata. Inspect actual record piece counts and exact encoded length gates in later publication audit. This is a lead, not a tested patch.
""")
