#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index('func selectNativeDict(')
b=s.index('\n// ',a)
base=s[a:b]
old='[]int{packDictMaxBytes, 64 << 10, 128 << 10, nativeDictMaxBytes}'
assert base.count(old)==1
print('package main\nimport "sync"\n')
for name,prefix in [('sixteen','16 << 10, '),('eight','8 << 10, 16 << 10, ')]:
    test=base.replace('func selectNativeDict(', 'func select'+name+'193(')
    print(test.replace(old,old.replace('{','{'+prefix)))
