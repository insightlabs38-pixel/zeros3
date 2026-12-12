#!/usr/bin/env python3
"""Directory occupancy for uniformly distributed digest prefixes.

This is a count model, not a filesystem allocation model. The block floor
only multiplies directory counts by a stated hypothetical per-directory
minimum; wide directories can consume several blocks. The store root is
excluded, and the two-level layout counts both levels independently.
"""
import argparse
import math

def nonempty(n, bits):
    buckets = 1 << bits
    return -buckets * math.expm1(n * math.log1p(-1 / buckets))

def directories(n, levels):
    return sum(nonempty(n, bits) for bits in levels)

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--block-floor", type=int, default=4096)
    args=ap.parse_args()
    print("ever_chunks retained_chunks layout ever_dirs retained_dirs empty_dirs floor_savings_bytes")
    for seen,keep in ((4096,512),(65536,8192),(262144,32768),(1048576,131072)):
        for label,levels in (("8bit",(8,)),("8+8bit",(8,16))):
            all_dirs=directories(seen,levels)
            current=directories(keep,levels)
            empty=all_dirs-current
            print(seen,keep,label,round(all_dirs),round(current),round(empty),round(empty*args.block_floor))

if __name__=="__main__":
    main()
