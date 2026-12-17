#!/usr/bin/env python3
from pathlib import Path
import re
import sys
src=Path(sys.argv[1]).read_text()
def grab(start):
    i=src.index(start);j=src.index('\n}',i)
    return src[i:j+2]
uses=['func isLowerHex(','func validBackupID(','func remoteKeyChars(','type remoteRootEntry struct {',
      'func (e remoteRootEntry) less(','type remoteRootManifest struct {','func putLenString(',
      'func (m *remoteRootManifest) encode(','func parseRemoteRootManifest(','type remoteProtID struct {']
const=[]
for k in ('remoteRootEntryBytes','remoteRootMagic','remoteRootMaxBytes'):
    m=re.search(r'^\s*'+k+r'\s*=\s*([^\n]+)$',src,re.M);assert m,k
    const.append(f'const {k} = {m.group(1)}')
parts=['package main\nimport("bytes";"crypto/sha256";"encoding/binary";"errors";"fmt";"math";"time")',*const,*(grab(u) for u in uses)]
parts.append('''
func decodeRowsMA5008(raw []byte, previous [3][]remoteProtID, deferRows bool) (*remoteRootManifest,[3][]remoteProtID,error){
 var rows [3][]remoteProtID
 if !deferRows || len(previous[1])+len(previous[2])==0 {
  // The authoritative stock allocation and exact two-kind split.
  var all []remoteProtID
  split:=-1
  m,err:=parseRemoteRootManifest(raw,func(n uint64){all=make([]remoteProtID,0,n)},func(e remoteRootEntry){
   if e.Kind==2 && split<0 {split=len(all)}
   all=append(all,remoteProtID{e.ID,e.Size})
  })
  if err!=nil{return nil,rows,err}
  if split<0{split=len(all)}
  rows[1],rows[2]=all[:split:split],all[split:]
  return m,rows,nil
 }
 var seen [3]int
 m,err:=parseRemoteRootManifest(raw,func(uint64){},func(e remoteRootEntry){
  k:=e.Kind
  row:=remoteProtID{e.ID,e.Size}
  prior, n := previous[k],seen[k]
  seen[k]++
  if rows[k]==nil {
   if n<len(prior)&&prior[n]==row{return}
   rows[k]=append(make([]remoteProtID,0,max(n+1,len(prior))),prior[:n]...)
  }
  rows[k]=append(rows[k],row)
 })
 if err!=nil{return nil,[3][]remoteProtID{},err}
 for k:=1;k<3;k++ {
  if rows[k]==nil{ rows[k]=previous[k][:seen[k]:seen[k]] }
 }
 return m,rows,nil
}
''')
Path(sys.argv[2]).write_text('\n'.join(parts))
