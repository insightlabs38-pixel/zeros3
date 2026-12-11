from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func nsCheckRows(');b=s.index('\n// nsPage',a)
q=s[a:b]
q=q.replace('func nsCheckRows(b []byte, hist bool, strs []string, scratch *[]byte, buckets map[string]int) (int, error) {','''var ma1638Experiment bool

func nsCheckRows(b []byte, hist bool, strs []string, scratch *[]byte, buckets map[string]int) (int, error) {
	if ma1638Experiment && !hist {
		return nsCheckObjectRowRuns(b,strs,scratch,buckets)
	}''')
q+='''
func nsCheckObjectRowRuns(b []byte,strs []string,scratch *[]byte,buckets map[string]int)(int,error){
	p,_:=nsParsePage(b)
	var key,payload []byte
	var current string
	pending,n:=0,0
	flush:=func(){ if pending!=0 { buckets[current]+=pending } }
	for pos:=0;pos<len(p.rows);n++ {
		var err error
		if pos,key,payload,err=p.row(pos,key);err!=nil{
			flush()
			return n,err
		}
		*scratch,_,err=objectRoot(payload,(*scratch)[:0],strs)
		if pending!=0&&len(key)>len(current)&&key[len(current)]==0&&bytes.HasPrefix(key,[]byte(current)){
			pending++
		}else{
			flush()
			current=string(key[:bytes.IndexByte(key,0)])
			pending=1
		}
		if err!=nil{
			flush()
			return n,err
		}
	}
	flush()
	return n,nil
}
'''
s=s[:a]+q+s[b:];p.write_text(s)
