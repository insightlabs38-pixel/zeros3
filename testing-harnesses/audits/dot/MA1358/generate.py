from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1356/src/ma1356_list_handles_linux_test.go').read_text().replace('MA1356','MA1358').replace('ma1356','ma1358').replace('AdaptiveListOrder','ListChurnControls')
s=s.replace('{"fd-limited-clustered", 72, 22}', '{"fd-limited-clustered", 72, 22}, {"front-scatter",72,22}')
s=s.replace('lane.name == "fd-limited-clustered" {','lane.name == "fd-limited-clustered" || lane.name=="front-scatter" {')
a='if lane.name == "interleaved" || lane.name == "fd-saturated" {\n\t\t\t\t\t\tid = i*lane.groups + g\n\t\t\t\t\t}'
assert s.count(a)==1
s=s.replace(a,a+''' else if lane.name=="front-scatter"{
 if i==0{id=g}else{id=lane.groups+g*(lane.per-1)+i-1}
}''')
s=s.replace('for slot := range 2 {','for slot := range 3 {').replace('(pair + slot) % 2','(pair + slot) % 3')
a='var first [65]int32'
i=s.index(a)
j=s.index('\n\t\t\t\t\t\t}',i)
assert 'distinct > slots' in s[i:j]
s=s[:i]+'''window:=min(len(page.contents),2*slots)
    crowded:=func(at int)bool{
     var first [65]int32
     n:=0
     for _,obj:=range page.contents[at:at+window]{
      pos,ok:=st.lookup(obj.entry.manifestSHA256)
      if !ok||slices.Contains(first[:n],pos.pack){continue}
      first[n]=pos.pack;n++
      if n>slots{return true}
     }
     return false
    }
    grouped=crowded(0)
    if grouped&&mode==2 {grouped=crowded((len(page.contents)-window)/2)}
'''+s[j:]
a='if grouped != (mode != 0 && lane.name == "fd-saturated") {'
assert s.count(a)==1
s=s.replace(a,'if grouped != (mode!=0&&lane.name=="fd-saturated"||mode==1&&lane.name=="front-scatter"){')
(p/'src/ma1358_list_handles_linux_test.go').write_text(s)
