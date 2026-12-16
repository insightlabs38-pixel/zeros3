from pathlib import Path
from tempfile import TemporaryDirectory
import json,sys
from footer import parse,Refusal
p=Path(sys.argv[1]);raw=p.read_bytes()
baseline=parse(p)
p0=baseline["postscript"][0]
a,b,_=next(x for x in baseline["metadata"] if x[2]==3)
cases=[
    ("truncated",raw[:-1]),("leading_magic",b"NONE"+raw[4:]),
    ("future_version",raw[:-8]+b"\x02\x00"+raw[-6:]),
    ("invalid_ps_root",raw[:p0]+b"\xff\xff\xff\x7f"+raw[p0+4:]),
    ("invalid_footer_root",raw[:a]+b"\xfc\xff\xff\x7f"+raw[a+4:]),
]
with TemporaryDirectory() as d:
    p=Path(d)/"fixture.vortex"
    for name,r in cases:
        p.write_bytes(r)
        try:parse(p)
        except Refusal as e: print(json.dumps(dict(case=name,refused=str(e))))
        else: raise AssertionError(name)
