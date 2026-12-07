#!/usr/bin/env python3
"""Independent scalar CDC-v1 reference and density decision counts."""
import argparse
from pathlib import Path
import hashlib
import json
MASK=(1<<64)-1
GEAR=[int.from_bytes(hashlib.sha256(f"ZeroS3/CDCv1/GearTable/{i}".encode()).digest()[:8],"big") for i in range(256)]

def count(data):
    blocks,phases,enabled,probed,enabled_bytes,scanned=0,0,0,0,0,0
    at=0
    while at<len(data):
        end=min(at+262144,len(data))
        pos=at+16384-16
        if pos>=end:
            blocks+=1;break
        h=0
        for offset in range(pos,min(at+16384-1,end)):
            h=((h<<1)+GEAR[data[offset]])&MASK
        pos=max(pos,min(at+16384-1,end))
        cut=False
        for stop,mask in ((min(at+65536-1,end),65535),(end,32767)):
            phases+=1
            run=False
            if stop-pos>=8192:
                probed+=1
                step=(stop-pos)//5
                n=0
                for j in range(5):
                    k=pos+j*step
                    b=bytes([data[k]])*8
                    if data[k:k+8]==b and data[k+56:k+64]==b:n+=1
                run=n>=3
            if run:enabled+=1
            start=pos
            while pos<stop:
                h=((h<<1)+GEAR[data[pos]])&MASK
                pos+=1
                if h&mask==0:
                    cut=True
                    break
            scanned+=pos-start
            if run:enabled_bytes+=pos-start
            if cut:break
        blocks+=1
        at=pos
    return dict(blocks=blocks,phases=phases,probed=probed,enabled=enabled,scanned=scanned,enabled_bytes=enabled_bytes)

def main():
    cli=argparse.ArgumentParser();cli.add_argument("engine");cli.add_argument("go_tool");args=cli.parse_args()
    for key,file in (("engine",args.engine),("go_tool",args.go_tool)):
        data=Path(file).read_bytes()
        print(json.dumps(dict(cohort=key,sha256=hashlib.sha256(data).hexdigest(),bytes=len(data),**count(data)),sort_keys=True))
if __name__=="__main__":
    main()
