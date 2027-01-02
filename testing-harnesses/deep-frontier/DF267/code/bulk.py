#!/usr/bin/env python3
"""Load, export and digest of an N-Triples file, a new process each, three times, beside Oxigraph's store. usage: bulk.py ZEROS3 FILE WORK"""
import sys,subprocess,time,json,os,shutil,statistics as st,hashlib,multiprocessing as mp
z,f,w=sys.argv[1:]; r={}
def run(k,*a):
    t=time.time(); p=subprocess.Popen([z,*a],stdout=subprocess.PIPE); out=p.stdout.read(); _,s,u=os.wait4(p.pid,0); assert s==0; r.setdefault(k,[]).append((time.time()-t,u.ru_utime+u.ru_stime,u.ru_maxrss/1e3)); return json.loads(out) if out else None
size=lambda d:sum(os.path.getsize(os.path.join(a,x)) for a,_,l in os.walk(d) for x in l)/1e6
def ox(q):
    import pyoxigraph as o,resource
    shutil.rmtree(w+'/ox',ignore_errors=True); t=time.time(); s=o.Store(w+'/ox'); s.bulk_load(path=f,format=o.RdfFormat.N_TRIPLES); s.flush(); a=time.time()-t; c=resource.getrusage(resource.RUSAGE_SELF); t=time.time(); s.dump(w+'/ox.nq',format=o.RdfFormat.N_QUADS); q.put((a,c.ru_utime+c.ru_stime,c.ru_maxrss/1e3,time.time()-t))
O=[]
os.makedirs(w,exist_ok=True)
for i in range(3):
    shutil.rmtree(w+'/s',ignore_errors=True); g=run('create','rdf','create','-store',w+'/s')['id']
    run('load','rdf','load','-store',w+'/s',g,f,'-format','ntriples'); run('export','rdf','export','-store',w+'/s',g,'-out',w+'/o.nq'); d=run('digest','rdf','digest','-store',w+'/s',g)
    q=mp.Queue(); p=mp.Process(target=ox,args=(q,)); p.start(); O.append(q.get()); p.join()
m=lambda l,i:st.median(x[i] for x in l)
for k in ('load','export','digest'): print('zeros3 %-7s %6.1f s  CPU %6.1f s  peak %6.0f MB'%(k,m(r[k],0),m(r[k],1),m(r[k],2)))
print('zeros3 store %.0f MB'%size(w+'/s'))
print('oxigraph load  %6.1f s  CPU %6.1f s  peak %6.0f MB; export %.1f s; store %.0f MB'%(m(O,0),m(O,1),m(O,2),m(O,3),size(w+'/ox')))
print(d)
