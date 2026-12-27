from pathlib import Path
import hashlib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (g *cpGen) walk(');b=s.index('// flushed lets',a);stock=s[a:b]
c=s.index('func (s *Store) CorpusStream(');e=s.index('func cpNames(',c)
oracle='package main\nimport("context";"errors";"cmp";"encoding/hex";"encoding/json";"archive/tar";"fmt";"io")\n'+stock.replace('func (g *cpGen) walk(', 'func (g *cpGen) stockWalk2132(',1)+s[c:e].replace('func (s *Store) CorpusStream(', 'func (s *Store) stockCorpusStream2132(',1).replace('g.walk(', 'g.stockWalk2132(')
helper='''// cpGlobalPrefix bounds a small finite prefix of the existing global order.
func cpGlobalPrefix(from, count, rank, world, total int64) int64 {
 if from<0 || count<=0 || world<=0 || rank<0 || rank>=world || from>math.MaxInt64-count {return 0}
 last:=from+count-1
 if last>(math.MaxInt64-rank-1)/world{return 0}
 n:=last*world+rank+1
 if n>total/8{return 0}
 return n
}

type cpPrefixHeap []cpKeyed
func(h cpPrefixHeap)Len()int{return len(h)}
func(h cpPrefixHeap)Less(i,j int)bool{
 return h[i].k>h[j].k || h[i].k==h[j].k&&h[i].at>h[j].at
}
func(h cpPrefixHeap)Swap(i,j int){h[i],h[j]=h[j],h[i]}
func(h *cpPrefixHeap)Push(x any){*h=append(*h,x.(cpKeyed))}
func(h *cpPrefixHeap)Pop()any{l:=*h; x:=l[len(l)-1]; l[len(l)-1]=cpKeyed{}; *h=l[:len(l)-1];return x}
func(h *cpPrefixHeap)offer(x cpKeyed, limit int64){
 if int64(len(*h))<limit {
  *h=append(*h,x)
  if int64(len(*h))==limit{heap.Init(h)}
  return
 }
 top:=(*h)[0]
 if x.k<top.k||x.k==top.k&&x.at<top.at{
  (*h)[0]=x
  heap.Fix(h,0)
 }
}

'''
old='''\tcase "global":
\t\tvar all []cpKeyed
\t\tfor i := range pages {'''
new='''\tcase "global":
\t\t// Read and prove every page, but retain only the exact prefix when
\t\t// a small finite rank interval cannot consume the rest of the order.
\t\tlimit:=cpGlobalPrefix(from,count,rank,world,g.head.Samples)
\t\tvar all cpPrefixHeap
\t\tvar ordinal int64
\t\tfor i := range pages {'''
assert stock.count(old)==1;t=stock.replace(old,new,1)
old='''\t\t\t\t\tall = append(all, cpKeyed{cpOrderKey(plan.Seed, plan.Epoch, hex.EncodeToString(r.id[:])), int64(len(all)), r})'''
new='''\t\t\t\t\tx:=cpKeyed{cpOrderKey(plan.Seed,plan.Epoch,hex.EncodeToString(r.id[:])),ordinal,r}
\t\t\t\t\tif limit==0{all=append(all,x)}else{all.offer(x,limit)}
\t\t\t\t\tordinal++'''
assert t.count(old)==2;t=t.replace(old,new,1)
d=Path(__file__).parent;(d/'candidate.go').write_text(s[:a].removesuffix('// walk calls fn for the samples that plan gives rank, from its own position from on, at most count of them (count < 0: all).\n')+helper+'// walk calls fn for the samples that plan gives rank, from its own position from on, at most count of them (count < 0: all).\n'+t+s[b:]);(d/'stock_oracle_test.go').write_text(oracle)
