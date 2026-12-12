from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) scanLooseLive(');z=s.index('\nfunc (s *Store) summarizeTargets',a)
helper='''// A read-only rebalance census does not need individual leaf path strings.
func (s *Store) ma2279ScanLooseLive(referenced map[string]bool)(map[[32]byte]int64,error){
 out:=map[[32]byte]int64{}
 root:=filepath.Join(s.root,"chunks")
 info,err:=os.Lstat(root)
 if err!=nil{
  if os.IsNotExist(err){return out,nil}
  return out,err
 }
 if !info.IsDir(){return out,nil}
 var walk func(string)error
 walk=func(parent string)error{
  entries,err:=os.ReadDir(parent)
  if err!=nil&&!os.IsNotExist(err){return err}
  for _,d:=range entries{
   if d.IsDir(){
    if err:=walk(filepath.Join(parent,d.Name()));err!=nil{return err}
    continue
   }
   if !referenced[d.Name()]{continue}
   sum,herr:=decodeHexSHA256(d.Name())
   if herr!=nil{continue}
   fi,err:=d.Info()
   if err!=nil{return err}
   out[sum]=fi.Size()
  }
  return nil
 }
 return out,walk(root)
}
'''
p.write_text(s[:z]+'\n'+helper+s[z:])
