"""Break-even model for traced body-ReaderAt calls, not a remote-service benchmark."""
from pathlib import Path
import re
import sys

def parse(p):
    for lane, out, calls, n in re.findall(
        r'lane=(\S+) output=(\d+) body_calls=(\d+) body_bytes=(\d+)',p.read_text()
    ):
        yield lane, (int(out),int(calls),int(n))
base, patched = (dict(parse(Path(p))) for p in sys.argv[1:3])
print('lane,net_MiB_s,stock_body_calls,candidate_body_calls,stock_body_B,candidate_body_B,max_extra_latency_ms')
for lane in base.keys() & patched.keys():
    out, bc, bb = base[lane]
    other, pc, pb = patched[lane]
    assert out == other
    for mibs in [10, 40, 100, 400, 1024]:
        # Equality in bytes / throughput + calls * fixed cost, ignoring CPU.
        # For non-positive dc this break-even form is not meaningful.
        limit = (1000 * (bb-pb) / ((pc-bc)*mibs*2**20)) if pc > bc else ''
        print(lane,mibs,bc,pc,bb,pb,limit,sep=',')
