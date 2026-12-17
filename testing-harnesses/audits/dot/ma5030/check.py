"""Keep the accepted measurement driver, with a preregistered warm CPU control."""
import hashlib
from pathlib import Path
import os

p=Path("ma5020/check.py")
raw=p.read_bytes()
assert hashlib.sha256(raw).hexdigest()=="d4a87ce769767cfbde9bd9e4d7838c8cd216410055bee73a3338bc741cdb732b"
assert os.environ.get("GOMAXPROCS")=="2"
src=raw.decode()
def one(a,b):
    global src
    assert src.count(a)==1,a
    src=src.replace(a,b)
one('                    pre_io=io_counters(pid)','''                    # Same fixed, unmeasured warm-up and settle in each arm.
                    for k in sorted(bodies)[:5]:
                        assert g["request"](port,"GET","/b/"+k)==bodies[k]
                    time.sleep(.125)
                    pre_io=io_counters(pid)''')
one('((1,0,5,18),(1,1,2,8),(8,0,2,1))','((1,0,7,28),(1,1,3,12),(8,0,2,1))')
one('                "rounds":rounds,"signed_verified":3*rounds*len(bodies)},sort_keys=True),flush=True)',
'''                "rounds":rounds,"signed_verified":3*rounds*len(bodies),
                "median_stock_relative_spread":statistics.median(
                    abs(r["A"]["cpu_ns"]-r["C"]["cpu_ns"])/(0.5*(r["A"]["cpu_ns"]+r["C"]["cpu_ns"])) for r in allrows
                )},sort_keys=True),flush=True)''')
exec(compile(src,"ma5020/check.py (fixed 2-P warmed control)","exec"),
     {"__name__":"__main__","__file__":str(p)})
