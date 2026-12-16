"use strict";
const fs=require("node:fs"), {createHash}=require("node:crypto");
function analyze(text,eviction="lru") {
  if (!["lru","fifo","sieve"].includes(eviction))throw Error("unknown eviction");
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
    let hit=0,used=0,prefRead=0,demandRead=0,preUseful=0,evict=0,mutatorPurges=0,misses=0,preRequests=0,refreshes=0,sieveClears=0;
    let oldest=null,newest=null,hand=null;
    function remove(id,why){
      const item=cache.get(id);
      if(eviction==="sieve"){
        if(hand===item)hand=item.newer;
        if(item.older)item.older.newer=item.newer;else oldest=item.newer;
        if(item.newer)item.newer.older=item.older;else newest=item.older;
      }
      cache.delete(id);used-=item.bytes;
      const s=byKey.get(item.k);s.delete(id);if(s.size===0)byKey.delete(item.k);
      if(why==="evict")evict++;else if(why==="mutate")mutatorPurges++;
    }
    function reset(k){for(const id of (byKey.get(k)||[]))remove(id,"mutate");history.delete(k)}
    function get(e,i,pref,admit){
      const id=e.k+":"+i, n=Math.min(page,e.size-i*page);
      const x=cache.get(id);
      if(x){
        if(!pref){hit++;if(x.pre){preUseful+=n;x.pre=false}}
        if(eviction==="lru"){cache.delete(id);cache.set(id,x);refreshes++}
        if(eviction==="sieve"&&!x.visited){x.visited=true;refreshes++}return;
      }
      if(pref){prefRead+=n;preRequests++}else{demandRead+=n;misses++}
      if(!admit||n>cap)return;
      while(used+n>cap){
        if(eviction!=="sieve"){remove(cache.keys().next().value,"evict");continue}
        let item=hand||oldest;
        if(!item)throw Error("empty eviction queue");
        while(item.visited){item.visited=false;sieveClears++;item=item.newer||oldest}
        hand=item.newer;remove(item.id,"evict");
      }
      const item={bytes:n,k:e.k,pre:pref};
      if(eviction==="sieve"){
        Object.assign(item,{id,visited:false,older:newest,newer:null});
        if(newest)newest.newer=item;else oldest=item;
        newest=item;
      }
      cache.set(id,item);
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
    return {page,cap,rule,predict,demandRead,prefRead,total:demandRead+prefRead,hit,misses,preUseful,preRequests,evict,mutatorPurges,refreshes,sieveClears};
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
const reference=(function analyze(text,eviction="lru") {
  if (!["lru","fifo","sieve"].includes(eviction))throw Error("unknown eviction");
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
    let hit=0,used=0,prefRead=0,demandRead=0,preUseful=0,evict=0,mutatorPurges=0,misses=0,preRequests=0,refreshes=0,sieveClears=0;
    const fifo=[]; let cursor=null;
    function remove(id,why){
      const item=cache.get(id);
      if(eviction==="sieve"){
        const j=fifo.indexOf(id);if(j<0)throw Error("missing reference entry");
        if(cursor!==null&&j<cursor)cursor--;
        fifo.splice(j,1);
        if(cursor===fifo.length)cursor=null;
        if(cursor!==null&&cursor>fifo.length)throw Error("bad cursor");
      }
      cache.delete(id);used-=item.bytes;
      const s=byKey.get(item.k);s.delete(id);if(s.size===0)byKey.delete(item.k);
      if(why==="evict")evict++;else if(why==="mutate")mutatorPurges++;
    }
    function reset(k){for(const id of (byKey.get(k)||[]))remove(id,"mutate");history.delete(k)}
    function get(e,i,pref,admit){
      const id=e.k+":"+i, n=Math.min(page,e.size-i*page);
      const x=cache.get(id);
      if(x){
        if(!pref){hit++;if(x.pre){preUseful+=n;x.pre=false}}
        if(eviction==="lru"){cache.delete(id);cache.set(id,x);refreshes++}
        if(eviction==="sieve"&&!x.visited){x.visited=true;refreshes++}return;
      }
      if(pref){prefRead+=n;preRequests++}else{demandRead+=n;misses++}
      if(!admit||n>cap)return;
      while(used+n>cap){
        if(eviction!=="sieve"){remove(cache.keys().next().value,"evict");continue}
        if(cursor===null)cursor=0;
        let idAt=fifo[cursor];
        while(cache.get(idAt).visited){
          cache.get(idAt).visited=false;sieveClears++;
          cursor=(cursor+1)%fifo.length;idAt=fifo[cursor];
        }
        remove(idAt,"evict");
      }
      const item={bytes:n,k:e.k,pre:pref};
      if(eviction==="sieve"){item.visited=false;fifo.push(id)}
      cache.set(id,item);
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
    return {page,cap,rule,predict,demandRead,prefRead,total:demandRead+prefRead,hit,misses,preUseful,preRequests,evict,mutatorPurges,refreshes,sieveClears};
  }
  const rows=[];
  for(const p of [65536]){
    rows.push(arm(p,0,"bounded","none"));
    for(const c of [16]){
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
});
const name=process.argv[2];if(!name)throw Error("usage: node replay.js pinned_IBMObjectStoreSample");
const b=fs.readFileSync(name);
if(createHash("sha1").update("blob "+b.length+"\0").update(b).digest("hex")!=="1373fcc082d1ad3e9841d0bb90496868afe7d214")throw Error("wrong pinned source");
const input=b.toString("utf8"),out=Object.fromEntries(["lru","fifo","sieve"].map(k=>[k,analyze(input,k)]));
const result=out.lru.rows.map((x,i)=>({page:x.page,cap:x.cap,rule:x.rule,predict:x.predict,lru:x.total,fifo:out.fifo.rows[i].total,sieve:out.sieve.rows[i].total,lruRefreshes:x.refreshes,sieveVisitedSets:out.sieve.rows[i].refreshes,sieveVisitedClears:out.sieve.rows[i].sieveClears}));
for(const x of reference(input,"sieve").rows){
 const y=result.find(r=>r.page===x.page&&r.cap===x.cap&&r.rule===x.rule&&r.predict===x.predict);
 if(y?.sieve!==x.total||y?.sieveVisitedClears!==x.sieveClears)throw Error("SIEVE hand reference mismatch");
}
const make=(i,d)=>i+" REST.GET.OBJECT k"+d+" 16384 0 16383";const toy=[...Array.from({length:256},(_,i)=>make(i,i)),make(256,0),make(257,256),make(258,0)].join("\n");
const arm=x=>analyze(toy,x).rows.find(r=>r.page===16384&&r.cap===4194304&&r.rule==="all"&&r.predict==="none");
if(arm("sieve").hit!==2||arm("fifo").hit!==1||arm("lru").hit!==2||arm("sieve").sieveClears!==1)throw Error("hand toy mismatch");
process.stdout.write(JSON.stringify(result,null,2)+"\n");
