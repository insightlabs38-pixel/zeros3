from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
x='wins  *sync.Pool // LZRC only: decode windows whose prefix already holds data'
assert s.count(x)==1
s=s.replace(x,'wins interface{Get() any;Put(any)} // LZRC only: a decode window with its dictionary prefix')
(p/'src/zeros3.go').write_text(s)
s=(p.parent/'ma1475/src/ma1475_test.go').read_text().replace('1475','1477').replace('NativeDictionaryWindows','BoundedDictionaryWindows')
s=s.replace('}{{8, 16 << 10}, {24, 128 << 10}}','}{{8, 16<<10}, {24,128<<10}, {8,240<<10}}')
s=s.replace('j < 2','j < 4').replace('(p + j) % 2','(p+j)%4')
s=s.replace('runtime.GC()\n\t\t\t\truntime.GC()','ma1477Spill=make(chan *[]byte,8)\n runtime.GC()\n runtime.GC()')
s=s.replace('row.wins = newDictWins(s.dict.data)\n\t\t\t\t\t\torig := row.wins.New\n\t\t\t\t\t\trow.wins.New = func() any {','w:=newDictWins(s.dict.data)\n row.wins=w\n orig:=w.New\n w.New=func()any{')
a='''return x
						}
					}'''
assert s.count(a)==1
s=s.replace(a,a+''' else if arm>=2{
                       row.wins=&ma1477Window{
                         prefix:s.dict.data,own:make(chan *[]byte,arm-1),alloc:&created,bytes:&requested,
                       }
                    }''')
(p/'src/ma1477_test.go').write_text(s)
