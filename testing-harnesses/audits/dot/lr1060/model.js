"use strict";
const fs=require("node:fs"), {createHash}=require("node:crypto");
function analyze(text) {
  const lines=text.trimEnd().split(/\r?\n/);
  const events=[];let last=-1;
  for(const [i,line] of lines.entries()){
    const [ms,op,k,s,a,b]=line.trim().split(/\s+/);
    const time=Number(ms),size=Number(s);
    if(!Number.isSafeInteger(time)||time<last||!k||!op)throw Error("bad time or identity "+i);
    last=time;
    if(op==="REST.GET.OBJECT"){
      const lo=Number(a),hi=Number(b);
      if(![size,lo,hi].every(Number.isSafeInteger)||!(0<=lo&&lo<=hi&&hi<size))throw Error("bad inclusive range "+i);
      events.push({time,k,size,lo,hi,kind:"GET",partial:lo!==0||hi!==size-1});
    }else if(["REST.PUT.OBJECT","REST.COPY.OBJECT","REST.DELETE.OBJECT"].includes(op)){
      events.push({time,k,kind:"mutate"});
    }else if(op!=="REST.HEAD.OBJECT"){throw Error("unknown op "+i);}
  }
  const prev=new Map(), pairs={repeat:0,overlap:0,adjacent:0,disjoint:0};
  let logical=0,partial=0,gets=0,maxSize=0,prefixTrailing=0;
  for(const e of events){
    if(e.kind==="mutate"){prev.delete(e.k);continue}
    const q=prev.get(e.k);
    logical+=e.hi-e.lo+1;maxSize=Math.max(maxSize,e.size);gets++;partial+=+e.partial;
    if(q&&q.size===e.size&&q.partial&&e.time-q.time<=10000){
      if(e.lo===q.lo&&e.hi===q.hi)pairs.repeat++;
      else if(e.lo<=q.hi&&q.lo<=e.hi)pairs.overlap++;
      else if(e.hi+1===q.lo||q.hi+1===e.lo)pairs.adjacent++;
      else pairs.disjoint++;
      if(q.hi<65536&&e.lo>=e.size-65536&&e.lo>q.hi)prefixTrailing++;
    }
    prev.set(e.k,e);
  }
  function arm(page,cap,rule,predict){
    const cache=new Map(), byKey=new Map(), history=new Map();
    let hit=0,used=0,prefRead=0,demandRead=0,preUseful=0,evict=0,mutatorPurges=0,misses=0,preRequests=0;
    function remove(id,why){
      const item=cache.get(id);cache.delete(id);used-=item.bytes;
      const s=byKey.get(item.k);s.delete(id);if(s.size===0)byKey.delete(item.k);
      if(why==="evict")evict++;else if(why==="mutate")mutatorPurges++;
    }
    function reset(k){for(const id of (byKey.get(k)||[]))remove(id,"mutate");history.delete(k)}
    function get(e,i,pref,admit){
      const id=e.k+":"+i, n=Math.min(page,e.size-i*page);
      const x=cache.get(id);
      if(x){
        if(!pref){hit++;if(x.pre){preUseful+=n;x.pre=false}}
        cache.delete(id);cache.set(id,x);return;
      }
      if(pref){prefRead+=n;preRequests++}else{demandRead+=n;misses++}
      if(!admit||n>cap)return;
      while(used+n>cap)remove(cache.keys().next().value,"evict");
      cache.set(id,{bytes:n,k:e.k,pre:pref});
      const set=byKey.get(e.k)||new Set();set.add(id);byKey.set(e.k,set);
      used+=n;if(used>cap||used<0)throw Error("budget mismatch");
    }
    for(const e of events){
      if(e.kind==="mutate"){reset(e.k);continue}
      if(history.has(e.k)&&history.get(e.k).size!==e.size)reset(e.k);
      const old=history.get(e.k), start=Math.floor(e.lo/page), stop=Math.floor(e.hi/page);
      const sameOld=old&&old.size===e.size&&e.time-old.time<=10000;
      const overlaps=sameOld&&old.lo<=e.hi&&e.lo<=old.hi;
      const w=e.hi-e.lo+1;
      const admit=rule==="all" || (w<=cap/2 && (rule==="bounded"||overlaps));
      for(let j=start;j<=stop;j++)get(e,j,false,admit);
      if(admit&&e.partial&&predict!=="none"){
        if(predict==="next"&&(stop+1)*page<e.size)get(e,stop+1,true,true);
        if(predict==="tail"&&e.hi<page){
          const tail=Math.floor((e.size-1)/page);
          if(tail>stop)get(e,tail,true,true);
        }
      }
      history.set(e.k,e);
    }
    if(preUseful>prefRead)throw Error("prefetch gain double-counted");
    return {page,cap,rule,predict,demandRead,prefRead,total:demandRead+prefRead,hit,misses,preUseful,preRequests,evict,mutatorPurges};
  }
  const rows=[];
  for(const p of [16384,65536,262144]){
    rows.push(arm(p,0,"bounded","none"));
    for(const c of [4,16,64]){
      const cap=c<<20;
      for(const rule of ["all","bounded","overlap"]){
        rows.push(arm(p,cap,rule,"none"));
        if(rule==="bounded"){
          rows.push(arm(p,cap,rule,"next"));
          rows.push(arm(p,cap,rule,"tail"));
        }
      }
    }
  }
  return {lines:lines.length,gets,partial,logical,maxSize,pairs,prefixTrailing,rows};
}
const file=process.argv[2];
if(!file) throw Error("usage: node model.js /path/to/the/pinned/IBMObjectStoreSample");
const b=fs.readFileSync(file);
const sha=createHash("sha1").update("blob "+b.length+"\0").update(b).digest("hex");
if(sha!=="1373fcc082d1ad3e9841d0bb90496868afe7d214") throw Error("unexpected Git blob "+sha);
const fixture=analyze("0 REST.GET.OBJECT x 8192 0 4095\n1 REST.GET.OBJECT x 8192 0 4095\n2 REST.PUT.OBJECT x 8192\n3 REST.GET.OBJECT x 8192 0 4095\n");
const c=fixture.rows.find(x=>x.cap===4194304&&x.rule==="bounded"&&x.predict==="none"&&x.page===16384);
if(fixture.pairs.repeat!==1||c.hit!==1||c.mutatorPurges!==1||c.total!==16384)throw Error("epoch regression");
process.stdout.write(JSON.stringify(analyze(b.toString("utf8")),null,2)+"\n");
