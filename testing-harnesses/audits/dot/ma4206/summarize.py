from pathlib import Path
import re,sys
def read(p):
    d={}
    for l in Path(p).read_text().splitlines():
        if ' MA4206 family=' not in l: continue
        x=dict(re.findall(r'(\w+)=([\w-]+)',l))
        k=x['family'],x['flatten']
        assert k not in d
        d[k]=tuple(int(x[n]) for n in ("publish_delta_blocks","retained_latest","old_depth","now_depth","source_bytes",
                                         "shared_records_before","shared_records_after","shared_payload_before","shared_payload_after",
                                         "union_payload_before","union_payload_after"))
    assert len(d)==6
    return d
a,b=map(read,sys.argv[1:])
assert a==b
for s in ('olmo','pythia','smol'):
    orig=a[s,"false"]
    rew=a[s,"true"]
    assert orig[1]==rew[1] and rew[0]>0 and rew[2:4]==(2,1)
    print(s, 'shared records',rew[5:7], 'shared payload',rew[7:9], 'union',rew[9:11], 'source',orig[4],rew[4], 'ext4 live',rew[1], 'transient',rew[0])
