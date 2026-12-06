#!/usr/bin/env python3
import sys
from pathlib import Path
z=Path(sys.argv[1]).read_text()
a=z.index('func selectNativeDict(')
b=z.index('\n// ',a)
s=z[a:b]
def sub(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
sub('func selectNativeDict(', 'func instrument156(')
sub('maxDict int) *packDict {','maxDict int, small bool) trialReceipt156 {')
assert s.count('return nil')==2
s=s.replace('return nil','return trialReceipt156{}')
sub('for _, size := range []int{packDictMaxBytes, 64 << 10, 128 << 10, nativeDictMaxBytes} {',
'''sizes := []int{packDictMaxBytes, 64 << 10, 128 << 10, nativeDictMaxBytes}
	if small {
		sizes = []int{8 << 10, 16 << 10, packDictMaxBytes, 64 << 10, 128 << 10, nativeDictMaxBytes}
	}
	for _, size := range sizes {''')
sub('var best *packDict','var best int\n\tnets := make([]int64,len(cands))')
sub('if net > bestNet {','nets[i] = net\n\t\tif net > bestNet {')
sub('best, bestNet = d, net','best, bestNet = i, net')
sub('return best','return trialReceipt156{best:best, cands:cands, nets:nets, probeCount:len(probe), blockCount:blocks}')
print('package main\nimport "sync"\n')
print(s)
