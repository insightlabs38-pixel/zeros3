from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1354/src/ma1354_list_handles_linux_test.go').read_text().replace('ma1354','ma1356').replace('MA1354','MA1356').replace('ManifestOrder','AdaptiveListOrder')
a='{"fd-saturated", 72, 22}'
assert s.count(a)==1
s=s.replace(a,a+', {"fd-limited-clustered",72,22}')
s=s.replace('if lane.name == "fd-saturated" {','if lane.name == "fd-saturated" || lane.name=="fd-limited-clustered" {')
s=s.replace('if lane.name != "clustered" {','if lane.name == "interleaved" || lane.name=="fd-saturated" {')
s=s.replace('for slot := range 3 {','for slot := range 2 {').replace('(pair + slot) % 3','(pair + slot) % 2')
a='var order []key'
assert s.count(a)==1
s=s.replace(a,a+'''
     grouped:=false
     if mode!=0 {
        slots:=packFDLimit()
        st:=s.packSnap()
        if slots>=4&&slots<=32&&len(st.packs)>slots&&len(page.contents)>=256{
           var first [65]int32
           distinct:=0
           for _,obj:=range page.contents[:min(len(page.contents),2*slots)]{
              pos,ok:=st.lookup(obj.entry.manifestSHA256);if !ok {continue}
              if !slices.Contains(first[:distinct],pos.pack){
                 first[distinct]=pos.pack;distinct++
                 if distinct>slots{grouped=true;break}
              }
           }
        }
     }
''')
s=s.replace('if mode != 0 {\n\t\t\t\t\t\torder', 'if grouped {\n\t\t\t\t\t\torder')
s=s.replace('if mode != 0 {\n\t\t\t\t\t\t\tpos', 'if grouped {\n\t\t\t\t\t\t\tpos')
s=s.replace('if mode != 2 {','if !grouped {')
a='if maxHeld > 1 {'
s=s.replace(a,'''if grouped!=(mode!=0&&lane.name=="fd-saturated"){t.Fatal("unexpected locality gate",lane.name,mode,grouped)}
    '''+a)
s=s.replace('opens=%d held=%d','opens=%d held=%d grouped=%t').replace('opens, maxHeld)','opens, maxHeld,grouped)')
(p/'src/ma1356_list_handles_linux_test.go').write_text(s)
