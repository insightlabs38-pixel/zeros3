import sys,re,statistics as s
d={}
for l in open(sys.argv[1]):
 m=re.search(r'groupseek1175 cache=(\d+) phase=(\S+) width=(\d+) candidate=(\w+) rot=(\d+) cpu=(\d+) wall=(\d+) alloc=(\d+) table_reads=(\d+)',l)
 if m:
  cache,p,w,c,rot,cpu,wall,a,read=m.groups();d.setdefault((cache,p,int(w)),{}).setdefault(c,{})[int(rot)]=(int(cpu),int(wall),int(a),int(read))
for k,t in sorted(d.items()):
 a,b=t['false'],t['true'];z=sorted(set(a)&set(b))
 print(*k,'CPU/wall/alloc paired',*[round(s.median(b[i][j]/max(a[i][j],1) for i in z),3) for j in [0,1,2]],'reads/arm',a[z[0]][3],b[z[0]][3],'CPU median us',round(s.median(a[i][0] for i in z)/1000,1),round(s.median(b[i][0] for i in z)/1000,1),'wins',sum(b[i][0]<a[i][0] for i in z),len(z))
