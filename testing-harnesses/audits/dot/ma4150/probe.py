from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4098","4150").replace("MA4150_DIR","MA4098_DIR").replace("4150Window","4150RecordBytes").replace("ActiveModelWindowWidth","ActiveModelRecordWidth")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put("[]int{16<<10,32<<10,64<<10,128<<10,repModelWindow}","[]int{16<<10,64<<10,repModelWindow}")
put('mode := fmt.Sprintf("model-%d", width)','for _,cold:=range []bool{false,true}{\n mode:=fmt.Sprintf("record-%d-recompress-%v",width,cold)')
put('l.reclaim()\n\t\t\t\t\tl.close()',
    '''l.reclaim()
                    var recode RepackResult
                    if cold{
                        l.offline(func(){
                            var e error
                            recode,e=repackStore(l.dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true,KeepUnchanged:true})
                            mustOK(t,e)
                            if !recode.LiveSetOK{t.Fatal("unable to prove all live objects before recode")}
                        })
                    }
                    l.close()''')
put("tensorCount := 0","tensorCount,pr,pc:=0,0,0")
put('recipe.Ops[0].E!=width/word','recipe.Ops[0].E!=repModelWindow/word')
put('tensorCount++','''mem:=ch.Rep.Members[recipe.Ops[0].Res]
                        d:=rs.desc(mem.SHA)
                        if d==nil||d.Size!=mem.Size||len(d.Refs)<2{t.Fatal("native component geometry absent")}
                        for ix,ref:=range d.Refs{
                            if width!=repModelWindow&&(ref.Len>uint32(width)||ix<len(d.Refs)-1&&ref.Len!=uint32(width)){
                                t.Fatal("fixed physical width differs",ix,ref.Len,width)
                            }
                            if loc,ok:=l.s.packLookup(ref.SHA);ok{
                                if loc.codec==packCodecRaw{pr++}else{pc++}
                            }
                        }
                        tensorCount++''')
put('MA4150 ranges family=%s window=%d workload=%s','MA4150 ranges family=%s record=%d recompress=%v workload=%s')
put('family, width, group.name, wanted','family,width,cold,group.name,wanted')
put('MA4150 width family=%s mode=%s','MA4150 records family=%s mode=%s')
put('family, mode, len(raw), a-a0, b-b0, c-c0)', 'family,mode,len(raw),a-a0,b-b0,c-c0)\n t.Logf("MA4150 codecs family=%s mode=%s tensor_refs_raw=%d tensor_refs_compressed=%d repack_selected=%d",family,mode,pr,pc,recode.PacksSelected)')
put('''			}
			t.Logf("MA4150 exact:''','''             }
            }
			t.Logf("MA4150 exact:''')
put('"path/filepath"','"path/filepath"\n"strings"')
put("a, b, c := ma4150Footprint(t, l.dir)", """a, b, c := ma4150Footprint(t,l.dir)
                    ma4150Inventory(t,l.dir,family,mode)""")
s+="""
func ma4150Inventory(t *testing.T,root,family,mode string){
    by:=map[string][3]int64{}
    e:=filepath.WalkDir(root,func(path string,d fs.DirEntry,e error)error{
        if e!=nil{return e}
        if path==filepath.Join(root,"tmp"){return filepath.SkipDir}
        if d.IsDir(){return nil}
        item,e:=d.Info();if e!=nil{return e}
        if !item.Mode().IsRegular(){return nil}
        name,e:=filepath.Rel(root,path);if e!=nil{return e}
        first,_,sub:=strings.Cut(name,string(os.PathSeparator))
        if !sub{first="root:"+first}
        a:=by[first]
        a[0]+=item.Size()
        a[1]+=item.Sys().(*syscall.Stat_t).Blocks*512
        a[2]++
        by[first]=a
        return nil
    })
    mustOK(t,e)
    raw,e:=json.Marshal(by);mustOK(t,e)
    t.Logf("MA4150 physical family=%s mode=%s bytes_blocks_files=%s",family,mode,raw)
}
"""
b.write_text(s)
