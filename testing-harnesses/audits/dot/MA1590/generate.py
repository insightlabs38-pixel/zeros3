from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('type infState struct {')
b=s.index('\nvar (',a)
core=s[a:b]
c=core.index('\tout    [')
core=core[:c].replace('type infState struct','type ma1588Core struct')+'}\n'
old=s[a:b]
pads=old[c:old.rindex('}')].strip()
replacement=core+'\ntype infState struct{ma1588Core; '+pads+'\n}\ntype ma1588Pads struct{'+pads+'\n}\n'
s=s[:a]+replacement+s[b:]
a=s.index('func inflateInto(')
b=s.index('// inflateIn',a)
# The following comment starts with “inflateIn” and is unique.
old=s[a:b]
new=old.replace('return inflateIn(st,','return inflateIn(&st.ma1588Core,').replace('out, err := inflateIn(st,','out, err := inflateIn(&st.ma1588Core,')
x='func inflateInto(dst, src, dict []byte, limit int) ([]byte, error) {'
assert new.count(x)==1
new=new.replace(x,x+'\n\tif ma1588Split {return ma1588Inflate(dst,src,dict,limit)}')
other=old.replace('func inflateInto(', 'func ma1588Inflate(',1).replace('st := infPool.Get().(*infState)\n\tdefer infPool.Put(st)','st := ma1588TablePool.Get().(*ma1588Core)\n\tdefer ma1588TablePool.Put(st)')
other=other.replace('padded := st.in[:len(src)+16]','pads:=ma1588PadPool.Get().(*ma1588Pads)\n\tdefer ma1588PadPool.Put(pads)\n\tpadded := pads.in[:len(src)+16]').replace('st.out[:limit+infMargin]','pads.out[:limit+infMargin]')
s=s[:a]+'''var ma1588Split bool
var ma1588TablePool=sync.Pool{New:func()any{return new(ma1588Core)}}
var ma1588PadPool=sync.Pool{New:func()any{return new(ma1588Pads)}}
'''+new+other+s[b:]
x='func inflateIn(st *infState,'
assert s.count(x)==1
s=s.replace(x,'func inflateIn(st *ma1588Core,',1)
x='func infDynamic(br *infBits, st *infState)'
assert s.count(x)==1
s=s.replace(x,'func ma1588Dynamic(br *infBits, st *ma1588Core)',1)
s=s.replace('infDynamic(&br, st)','ma1588Dynamic(&br, st)')
s+='\nfunc infDynamic(br *infBits, st *infState) bool{return ma1588Dynamic(br,&st.ma1588Core)}\n' 
p.write_text(s)
s=p.read_text()
a=s.index('infPool      = sync.Pool{New:')
b=s.index('infFixedOnce',a)
frag=s[a:b]
assert frag.count('return new(infState)')==1
s=s[:a]+frag.replace('return new(infState)','ma1590BaseNew.Add(1); return new(infState)')+s[b:]
assert s.count('return new(ma1588Core)')==1 and s.count('return new(ma1588Pads)')==1
s=s.replace('return new(ma1588Core)','ma1590CoreNew.Add(1);return new(ma1588Core)')
s=s.replace('return new(ma1588Pads)','ma1590PadNew.Add(1);return new(ma1588Pads)')
s+='\nvar ma1590BaseNew,ma1590CoreNew,ma1590PadNew atomic.Int64\n'
p.write_text(s)
