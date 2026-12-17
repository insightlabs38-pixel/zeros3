#!/usr/bin/env python3
import pathlib
import re
import sys

src = pathlib.Path(sys.argv[1]).read_text()
def grab(start):
    i=src.index(start)
    j=src.index('\n}',i)
    return src[i:j+2]

orig=grab('func maintMergeSmall(')
assert 'cmp.Or(at[a.idx].Compare(at[b.idx]), cmp.Compare(a.ID, b.ID))' in orig
assert 'for _, u := range us[i : i+smallMergeFanIn]' in orig
head='''package main
import ("cmp"; "math"; "maps"; "os"; "slices"; "time")
type tier uint8
type probePack struct { path string }
type packState struct { packs []probePack }
type MaintReport struct { SmallMerged int }
const segPackCost = 4096
'''
body = '''
func compactMergeSmall(st *packState, small, sel []packUsage, rep *MaintReport,
 obs func(string) time.Time, rolling bool) []packUsage {
 if len(small) < smallMergeFanIn { return sel }
 chosen := map[int32]bool{}
 for _,u := range sel {chosen[u.idx]=true}
 type seal struct { pos int; at time.Time }
 byTier := map[tier][]seal{}
 for i,u := range small { if !chosen[u.idx] {byTier[u.tier]=append(byTier[u.tier],seal{pos:i})} }
 for _,t := range slices.Sorted(maps.Keys(byTier)) {
  us:=byTier[t]
  if len(us)<smallMergeFanIn {continue}
  for i:=range us {u:=small[us[i].pos];us[i].at=obs(st.packs[u.idx].path)}
  slices.SortStableFunc(us,func(a,b seal)int{
   return cmp.Or(a.at.Compare(b.at),cmp.Compare(small[a.pos].ID,small[b.pos].ID))
  })
  best,bestBytes,b:=0,int64(math.MaxInt64),int64(0)
  for i:=0;i+smallMergeFanIn<=len(us);i++{
   if rolling && i>0 {
    b-=small[us[i-1].pos].Size
    b+=small[us[i+smallMergeFanIn-1].pos].Size
   }else{
    b=0
    for _,u:=range us[i:i+smallMergeFanIn]{b+=small[u.pos].Size}
   }
   if b<bestBytes {best,bestBytes=i,b}
  }
  for _,e:=range us[best:best+smallMergeFanIn]{
   u:=small[e.pos]
   u.gain=max(u.gain,u.Reclaimable+segPackCost)
   u.optional=true
   sel=append(sel,u);rep.SmallMerged++
  }
 }
 return sel
}

func mergeStat(path string) time.Time {
 if fi,err:=os.Stat(path);err==nil{return fi.ModTime()}
 return time.Time{}
}
'''
stockInjected=orig.replace('func maintMergeSmall(', 'func stockMergeInjected(',1)
stockInjected=stockInjected.replace('rep *MaintReport)', 'rep *MaintReport, obs func(string) time.Time)',1)
stockInjected,n=re.subn(r'if fi, err := os.Stat\(st.packs\[u.idx\].path\); err == nil {\n\s*at\[u.idx\] = fi.ModTime\(\)\n\s*}', 'at[u.idx] = obs(st.packs[u.idx].path)',stockInjected)
assert n==1
fan=re.search(r'^const smallMergeFanIn = \d+$',src,re.M).group()
seg=re.search(r'^const segPackCost = .+$',src,re.M)
if seg:
    head=head.replace('const segPackCost = 4096',seg.group())
    for name in ('packHeaderSize','packFooterSize'):
        match=re.search(r'^\s*'+name+r'\s*=\s*(\d+)\s*$',src,re.M)
        assert match,name
        head+=f'const {name} = {match.group(1)}\n'
    head+='const packFixedBytes = packHeaderSize + packFooterSize\n'
else:
    assert re.search(r'\bsegPackCost\s+=\s+4096\b',src)
pathlib.Path(sys.argv[2]).write_text('\n'.join([head,grab('type packUsage struct {'),fan,orig,stockInjected,body]))
