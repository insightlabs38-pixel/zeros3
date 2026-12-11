from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1284/src/zeros3.go').read_text().replace('ma1284','ma1287')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1284/src/ma1284_test.go').read_text().replace('ma1284','ma1287').replace('MA1284','MA1287').replace('LiveLocalStorageReads','VerifiedStorageReads')
a='root := t.TempDir()'
assert t.count(a)==1
t=t.replace(a,'''root,e := os.MkdirTemp("../tmp","fixture-");mustOK(t,e)
                        t.Cleanup(func(){os.RemoveAll(root)})
                        var fs syscall.Statfs_t
                        mustOK(t,syscall.Statfs(root,&fs))
                        if fs.Type!=0xef53{t.Fatal("fixture is not on expected ext filesystem",fs.Type)}''')
a='local, e := os.Open(pack.path)'
assert t.count(a)==1
t=t.replace(a,'local, e := os.OpenFile(pack.path,os.O_RDWR,0)')
a='defer local.Close()'
assert t.count(a)==1
t=t.replace(a,a+'\n                        mustOK(t,local.Sync())')
a='ma1287Initial = ma1287Resident(local, int(pack.size))'
assert t.count(a)==1
t=t.replace(a,a+'''
                        if lane.name!="single-resident" && ma1287Initial>1{
                           t.Fatal("cold fixture did not establish residence contrast",ma1287Initial,pack.size)
                        }
''')
a='ma1287IO[4] = ma1287ReadBytes()'
assert t.count(a)==1
t=t.replace(a,a+'''
                        if ma1287Evict && ma1287AfterEviction>1{
                           t.Fatal("between-phase eviction did not establish contrast",ma1287BeforeUpload,ma1287AfterEviction)
                        }
''')
(p/'src/ma1287_test.go').write_text(t)
