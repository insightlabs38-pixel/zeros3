#!/usr/bin/env python3
"""Writer-only equivalence test for nested CRC32C; no reader change."""
from random import Random
from struct import pack
POLY = 0x82F63B78
MASK = (1 << 32) - 1

def gf_times(columns, value):
    acc = 0
    while value:
        i = (value & -value).bit_length() - 1
        acc ^= columns[i]
        value &= value - 1
    return acc

def gf_square(columns):
    return [gf_times(columns, value) for value in columns]

def table():
    single = [POLY] + [1 << i for i in range(31)]
    octet = gf_square(gf_square(gf_square(single)))
    powers = [octet]
    for _ in range(62):
        powers.append(gf_square(powers[-1]))
    return powers

POWERS = table()
BYTE = []
for k in range(256):
    for _ in range(8):
        k = (k >> 1) ^ (POLY if k & 1 else 0)
    BYTE.append(k)

def crc(data):
    c = MASK
    for b in data:
        c = BYTE[(b ^ c) & 0xff] ^ (c >> 8)
    return c ^ MASK

def compile_crc(left, right, nright):
    for i, power in enumerate(POWERS):
        if nright >> i & 1:
            left = gf_times(power,left)
    return left ^ right

def main():
    assert crc(b"123456789") == 0xe3069283
    rng=Random(811005)
    residue=crc(pack("<I",crc(b"")))
    totals=0
    for n in (0,1,2,7,15,31,33,56,63,64,65,127,128,129,255,256,257,4095,4096,4097,16383,16384,65536,1<<20):
        for pat in (b"\0",b"\xff",None):
            data=(pat*n if pat is not None else rng.randbytes(n))
            crc_body=crc(data)
            protected=data+pack("<I",crc_body)
            assert crc(protected)==residue
            head=pack("<BI",1,len(protected))
            expected=crc(head+protected)
            combined=compile_crc(crc(head),residue,len(protected))
            assert combined==expected,(n,combined,expected)
            assert compile_crc(crc(data[:n//2]),crc(data[n//2:]),n-n//2)==crc_body
            totals+=1
    print(f"exact={totals} residue={residue:08x}; round trip var sizes and independent split checks exact")
if __name__=="__main__":
    main()
