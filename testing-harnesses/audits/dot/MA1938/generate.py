from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (q *authSimilarityQuery) postingWindow(')
b=s.index('// authSoftLimit',a)
v=s[a:b]
assert v.count('best = append(best, ids...)')==1
skip=v.replace('postingWindow(', 'ma1938SkipWindow(',1).replace('best = append(best, ids...)','if len(ids)==0{continue}\n best = append(best, ids...)')
merge=v.replace('postingWindow(', 'ma1938MergeWindow(',1).replace('var best []uint32','''var one, two [authSimilarityRunScanLimit]uint32
 best:=one[:0]
 buf:=two[:scanLimit]
 ''',1)
i=merge.index('\t\tbest = append(best, ids...)')
j=merge.index('\n\t}\n\tbest = slices.DeleteFunc',i)
merge=merge[:i]+''' if len(ids)==0 {continue}
 merged:=ma1938Merge(best,ids,buf)
 if &buf[0]==&one[0]{buf=two[:scanLimit]}else{buf=one[:scanLimit]}
 best=merged'''+merge[j:]
merge=merge.replace('return best[max(0, len(best)-limit):], nil','return slices.Clone(best[max(0,len(best)-limit):]),nil')
helper='''
func ma1938Merge(a,b,temporary []uint32) []uint32 {
 i,j,w:=len(a),len(b),len(temporary)
 for w>0&&(i>0||j>0){
  var x uint32
  if j==0||i>0&&a[i-1]>b[j-1]{i--;x=a[i]}else if i==0||b[j-1]>a[i-1]{j--;x=b[j]}else{i--;j--;x=a[i]}
  w--
  temporary[w]=x
 }
 return temporary[w:]
}

'''
p.write_text(s[:b]+skip+merge+helper+s[b:])
