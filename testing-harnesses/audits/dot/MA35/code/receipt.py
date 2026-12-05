"""Compact normalized raw measurements, without private machine paths."""
import pathlib,re,sys
src=pathlib.Path(sys.argv[1]);kind=sys.argv[2]
spec={"matched":"MA35CPU","isolate":"MA35ISO","native":"MA35NATIVE"}
for x in src.read_text().splitlines():
    if kind=="screen":
        m=re.match(r'(BenchmarkMA35PackUsage/\S+)\s+(\d+)\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',x)
        if m:print("\t".join(m.groups()))
    elif kind=="native":
        m=re.search(r'\b(?:MA35NATIVE(?:CROSS|_BENCH)?|LR24IDENTITY) .*',x)
        if m:print(m[0].rstrip())
        elif x.startswith(('--- PASS:', '--- FAIL:', 'PASS', 'FAIL')): print(x)
    else:
        m=re.search(r'\b'+spec[kind]+r' (.*)$',x)
        if m: print(m[1].rstrip())
