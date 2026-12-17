#!/usr/bin/env python3
import pathlib
import re
import sys
src=pathlib.Path(sys.argv[1]).read_text()
def grab(start):
    i=src.index(start);j=src.index('\n}',i)
    return src[i:j+2]
head='''package main
import("bytes";"encoding/json";"errors";"fmt";"io";"os";"path/filepath";"strings")
'''
for name in ('packHeaderSize','packFooterSize','remoteSidecarVersion','packFileSuffix','remoteBundleSuffix'):
    m=re.search(r'^\s*'+name+r'\s*=\s*(\d+|"[^"]+")',src,re.M)
    assert m,name
    head+=f'const {name} = {m.group(1)}\n'
stock=grab('func readRemoteSidecar(')
assert '\tdata, err := readBoundedFile(path, 64<<10)\n' in stock
parse=stock.replace('func readRemoteSidecar(path string)', 'func parseMA4992(path string, data []byte, err error)',1).replace('\tdata, err := readBoundedFile(path, 64<<10)\n','')
candidate='''
type memoMA4992 struct {
 data []byte
 parsed remoteSidecar
}
func decodeMA4992(path string,m memoMA4992)(remoteSidecar,[]byte,error){
 raw,e:=readBoundedFile(path,64<<10)
 if e==nil&&m.data!=nil&&bytes.Equal(raw,m.data) {return m.parsed,raw,nil}
 parsed,e:=parseMA4992(path,raw,e)
 return parsed,raw,e
}
'''
pathlib.Path(sys.argv[2]).write_text('\n'.join([head,
 grab('func isPackFileName('),grab('func readBoundedFile('),grab('type remoteSidecar struct {'),
 grab('func remoteObjectKeyOK('),grab('func (c remoteSidecar) validate('),stock,parse,candidate]))
