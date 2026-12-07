#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text().replace('LR279','LR280')
old='''	har, gi := os.Getenv("MA492_DATA"), os.Getenv("MA495_DATA")
	if har == "" || gi == "" {'''
new='''	har, gi := os.Getenv("MA492_DATA"), os.Getenv("MA495_DATA")
	dict, paths := os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if har == "" || gi == "" || dict == "" || paths == "" {'''
assert old in a
a=a.replace(old,new)
a=a.replace('''		filepath.Join(gi, "gisette-1024-none-v2.parquet"),''','''		filepath.Join(gi, "gisette-1024-none-v2.parquet"),
		filepath.Join(har, "har-561-uncompressed.parquet"),
		filepath.Join(dict, "gisette-dict-256-snappy-v1.parquet"),
		filepath.Join(paths, "go-src-paths-arrow.parquet"),''')
a=a.replace('''			call, e := (&repEnv{Limits: repProdLimits, Src: src}).open(root.Rep)
			src.close()
			mustOK(t, e)
			if call.Rep.Kind != repKindParquet {
				t.Fatal("native Parquet not selected")
			}''','''			call, e := (&repEnv{Limits: repProdLimits, Src: src}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindParquet {
				t.Fatal("native Parquet not selected")
			}
			recipe,e:=repSCparquetReadRecipe(call)
			src.close()
			mustOK(t,e)
			hold:=filepath.Base(path)=="har-561-uncompressed.parquet" || filepath.Base(path)=="gisette-dict-256-snappy-v1.parquet" || filepath.Base(path)=="go-src-paths-arrow.parquet"''')
a=a.replace('''				for _, n := range []int{16, 32, 48, 64, 96, 128} {
					for r := 0; r < 4; r++ {''','''				for _, n := range []int{16,32,48,64,96,128} {
					for _,mode:=range []string{"windows","cover","whole","union"}{
						lr280Geometry(t,filepath.Base(path),shape,mode,offsets[:n],span,int64(len(input)),recipe,len(call.Rep.Recipe),hold)
					}
					if !hold{continue}
					for r := 0; r < 4; r++ {''')
assert "if !hold" in a and 'recipe,e:=repSCparquetReadRecipe' in a
a+='''
func lr280Geometry(t *testing.T,file,shape,mode string,off []int64,span,size int64,r *repPQRecipe,recipeB int,hold bool){
 var parts []lr279Interval
 switch mode{
 case "union","cover":
   parts=lr279Intervals(off,span,mode=="cover")
 case "whole":
   parts=[]lr279Interval{{lo:0,hi:size}}
 default:
   for _,i:=range off{parts=append(parts,lr279Interval{lo:i,hi:i+span})}
 }
 var plain,packed,logical int64
 var segs int
 for _,p:=range parts{
  logical+=p.hi-p.lo
  i:=sort.Search(len(r.Segs),func(i int)bool{q:=&r.Segs[i];return q.Off+q.Total>p.lo})
  seen:=map[int]bool{}
  add:=func(j int){
   if seen[j]{return}
   seen[j]=true
   q:=&r.Segs[j]
   segs++
   if q.Comp==repPQCompNone {plain+=q.Total}else{packed+=q.Total}
  }
  for j:=i;j<len(r.Segs)&&r.Segs[j].Off<p.hi;j++{
   q:=&r.Segs[j]
   if q.Total>0{
    add(j)
    if q.Kind==repPQSegData&&q.DictSeg>=0&&q.DictSeg<len(r.Segs){add(q.DictSeg)}
   }
  }
 }
 t.Logf("LR280 geom file=%s shape=%s n=%d mode=%s hold=%t calls=%d recipeB=%d segments=%d expandedPlain=%d expandedPacked=%d logical=%d",file,shape,len(off),mode,hold,len(parts),recipeB,segs,plain,packed,logical)
}
'''
Path(sys.argv[2]).write_text(a)
