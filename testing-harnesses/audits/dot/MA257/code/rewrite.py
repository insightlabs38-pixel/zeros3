"""Test-only cache re-encoding for an explicitly marked disposable clone."""
import argparse
from pathlib import Path
import hashlib
import os
import struct
import tempfile
import zlib

MAX=64<<20
CUTOFF=4096-45-5
TABLE=[]
for n in range(256):
    for _ in range(8):
        n=(n>>1)^(0x82f63b78 if n&1 else 0)
    TABLE.append(n)

def crc32c(b):
    crc=0xffffffff
    for y in b:
        crc=TABLE[(crc^y)&255]^(crc>>8)
    return crc^0xffffffff

def dec(b,f):
    if len(b)<45 or len(b)>MAX or b[:4]!=b'ZPC1':
        raise ValueError('bad frame')
    if b[4:5].decode()+b[5:37].hex()!=f or struct.unpack('<I',b[37:41])[0]!=len(b)-45:
        raise ValueError('bad key or length')
    if struct.unpack('<I',b[-4:])[0]!=crc32c(b[:-4]):
        raise ValueError('bad CRC')
    q=zlib.decompressobj(wbits=-15)
    raw=q.decompress(b[41:-4],MAX+1)
    if len(raw)>MAX or not q.eof or q.unused_data or q.unconsumed_tail:
        raise ValueError('not one complete bounded DEFLATE stream')
    return raw

def run(root):
    if not (root/'.MA257_DISPOSABLE').is_file():
        raise ValueError('refusing an unmarked store')
    d=root/'plan-cache'
    b0=b1=p0=p1=converted=files=0
    payloads=hashlib.sha256()
    for f in sorted(d.iterdir()):
        if not f.is_file() or len(f.name)!=65:
            continue
        pre=f.stat()
        if pre.st_size>MAX:
            raise ValueError('entry exceeds bound')
        wire=f.read_bytes()
        raw=dec(wire,f.name)
        payloads.update(bytes.fromhex(f.name[1:])+hashlib.sha256(raw).digest())
        b0+=len(wire);p0+=pre.st_blocks*512;files+=1
        if len(raw)<=CUTOFF:
            body=struct.pack('<BHH',1,len(raw),len(raw)^65535)+raw
            x=wire[:37]+struct.pack('<I',len(body))+body
            x+=struct.pack('<I',crc32c(x))
            assert dec(x,f.name)==raw
            tmp=None
            try:
                with tempfile.NamedTemporaryFile(dir=d,prefix='ma257-',delete=False) as w:
                    w.write(x);tmp=Path(w.name)
                os.chmod(tmp,pre.st_mode&0o777)
                os.utime(tmp,ns=(pre.st_atime_ns,pre.st_mtime_ns))
                os.replace(tmp,f);tmp=None
            finally:
                if tmp is not None:
                    tmp.unlink(missing_ok=True)
            converted+=1
        new=f.stat()
        assert new.st_mtime_ns==pre.st_mtime_ns
        b1+=new.st_size;p1+=new.st_blocks*512
    print(f'files={files} rewritten={converted} bytes={b0}:{b1} blocks={p0}:{p1} payload_set={payloads.hexdigest()}')
    if p1>p0:
        raise ValueError('physical allocation grew')

if __name__=='__main__':
    p=argparse.ArgumentParser()
    p.add_argument('marked_test_store',type=Path)
    args=p.parse_args()
    run(args.marked_test_store.resolve())
