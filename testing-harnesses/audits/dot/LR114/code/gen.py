#!/usr/bin/env python3
"""Expose an exact authenticated page-decoding hook in a scratch copy."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func walkMetadataTree(')
j=s.index('\nfunc verifyMetadataArchive(',i)
f=s[i:j]
f=f.replace('func walkMetadataTree(', 'func walkMetadataTreeDecoded114(',1)
a='visit func([]byte, *objectEntry) error)'
assert f.count(a)==1
f=f.replace(a,'visit func([]byte, *objectEntry) error, decode func([32]byte,[]byte)(uint8,[]metadataPageEntry,error))')
a='decodeMetadataPage(data)'
assert f.count(a)==1
f=f.replace(a,'decode(sum,data)')
g=f.replace("walkMetadataTreeDecoded114(", "walkMetadataTreeFrags114(",1)
a="decode func([32]byte,[]byte)(uint8,[]metadataPageEntry,error))"
assert g.count(a)==1
g=g.replace(a,"decode func([32]byte,[]byte)(uint8,[]metadataPageEntry,error),leaf func([32]byte,[]metadataPageEntry)error)")
a="return count, nil"
assert g.count(a)==1
g=g.replace(a,"if level==0{if e:=leaf(sum,rows);e!=nil{return 0,e}};return count,nil")
sys.stdout.write(s+'\n'+f+'\n'+g)
