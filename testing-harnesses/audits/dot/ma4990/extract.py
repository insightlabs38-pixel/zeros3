#!/usr/bin/env python3
import pathlib
import re
import sys
src=pathlib.Path(sys.argv[1]).read_text()
def grab(start):
    i=src.index(start);j=src.index('\n}',i)
    return src[i:j+2]
orig=grab('func (s *Store) remoteCollectDue(')
first=orig.index('\n\tents,')
assert '\n\treturn false\n}' in orig
head='''package main
import("os";"path/filepath";"strings";"time")
type Store struct {root string;remoteCollected time.Time;remoteRecheck bool}
const tierCold=0
func tierPackDir(root string,_ int)string{return root}
'''
duration=re.search(r'^\s*remoteGrace\s*=\s*(\d+ \* time\.\w+)\s*$',src,re.M)
assert duration
head+=f'const remoteGrace = {duration.group(1)}\n'
for key in ('remoteRetiredSuffix','remoteSidecarSuffix','packFileSuffix','remoteStubMagic'):
    val=re.search(r'^\s*'+key+r'\s*=\s*("[^"]+")',src,re.M)
    assert val,key
    head+=f'const {key} = {val.group(1)}\n'
cand=orig[:first].replace('remoteCollectDue(', 'dueStream(')+'''
 dir:=tierPackDir(s.root,tierCold)
 f,e:=os.Open(dir)
 if e!=nil{return false}
 defer f.Close()
 for{
  names,e:=f.Readdirnames(128)
  for _,name:=range names{
   if strings.HasSuffix(name,remoteRetiredSuffix){return true}
   if id,ok:=strings.CutSuffix(name,remoteSidecarSuffix);ok&&!isRemoteStub(filepath.Join(dir,id+packFileSuffix)){return true}
  }
  if e!=nil||len(names)==0{return false}
 }
}
'''
pathlib.Path(sys.argv[2]).write_text('\n'.join([head,grab('func isRemoteStub('),orig,cand]))
