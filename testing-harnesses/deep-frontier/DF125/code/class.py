import json,sys,subprocess,os,gzip
S,C,binary,out=sys.argv[1:5]; dirs=sys.argv[5:]; Z=S+"/dl/x/zstd/zstd"; m=1e6
print("%-26s %8s %8s %8s %8s | %8s %8s %8s %6s"%("class","logical","zst3L","zst19L","gz6file","z3_ingst","z3_auth","z3_plan","cpu"))
for d in dirs:
    L=g=0
    for dp,_,fs in os.walk(os.path.join(C,d)):
        for f in fs:
            b=open(os.path.join(dp,f),"rb").read(); L+=len(b); g+=min(len(b),len(gzip.compress(b,6)))
    z=[int(subprocess.run(f"tar -C {C} --sort=name -cf - {d} | {Z} -q -T4 -{l} --long=27 -c | wc -c",shell=True,capture_output=True,text=True).stdout) for l in (3,19)]
    r=subprocess.run([S+"/bin/s3panel","-lane","import","-sys","zeros3","-bin",binary,"-online","-arm",d,"-work",S+"/w/imp","-out",out,"-corpus",C,"-only",d],capture_output=True,text=True)
    r=json.loads(r.stdout.splitlines()[0]); a=r["alloc"]; pc=a.get("plan-cache",0)
    q=r["quiet"]["alloc"]; print("quiet auth %.2f plan %.2f cpu %.1f passes %d"%((q["total"]-q.get("plan-cache",0))/m,q.get("plan-cache",0)/m,r["quiet"]["cpu"],r["quiet"]["passes"]),end="  ")
    print("%-26s %8.2f %8.2f %8.2f %8.2f | %8.2f %8.2f %8.2f %6.1f  hwm %.0f n %d"%(d,L/m,z[0]/m,z[1]/m,g/m,r["alloc_ingest"]["total"]/m,(a["total"]-pc)/m,pc/m,r["maint_cpu"],r["hwm"]/m,r["objects"]),flush=True)
