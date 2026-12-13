from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(a,b):
    global s
    assert a in s,a
    s=s.replace(a,b)
edit("reader.read(64*1024)", "reader.read(4*1024)")
edit("def encode(body,level,ctx=None):",'''def cost(d):
    # Both physical copies on v2, corresponding index entries,
    # the alternate copy's tag, and a complete extra pack envelope.
    return 2*(len(d)+16+52)+4+16+64

def charge(payload, body):
    return min(len(payload),len(body)) if len(payload) <= len(body)-max(1,len(body)//16) else len(body)

def encode(body,level,ctx=None):''')
edit("before=min(len(r.body),len(encode(r.body,level)))","before=charge(encode(r.body,level),r.body)")
edit("priced=len(encode(r.body,level,d))+36","priced=charge(encode(r.body,level,d),r.body)")
edit("improvement=baseline[r.digest]-len(p)-36","improvement=baseline[r.digest]-charge(p,r.body)")
edit("2*len(d)+128","cost(d)")
edit("2*len(models[k])+128","cost(models[k])")
edit("paid[k][0]-2*len(models[k])-128","paid[k][0]-cost(models[k])")
edit("min(len(r.body),len(encode(r.body,level)))","charge(encode(r.body,level),r.body)")
Path(sys.argv[2]).write_text(s)
