const model=function () {
  const Ki=1024;
  const scenes={
    balanced:Array.from({length:256},(_,i)=>({n:(11+i%13)*Ki,g:i%37===0?21:0,w:18+i%5})),
    heavyHistory:Array.from({length:256},(_,i)=>({n:(12+i%17)*Ki,g:i%23===0?37:0,w:i<96?12:i%7===0?180:62})),
    oversized:Array.from({length:180},(_,i)=>({n:i===80?1810*Ki:(15+i%15)*Ki,g:i%49===0?77:0,w:i===80?540:12+i%6})),
    small:Array.from({length:12},(_,i)=>({n:(8+i%9)*Ki,g:i%2?11:0,w:5+i%3}))
  };
  function slabs(seq,qmax){
    const batches=[];
    let at=0;
    for(const p of seq){
      let cur=batches.at(-1);
      if(!cur||cur.bytes+p.n+p.g>qmax){
        cur={start:at,bytes:0,jobs:[]};batches.push(cur);
      }
      cur.jobs.push({offset:at+p.g,n:p.n,w:p.w});
      cur.bytes+=p.n+p.g;at+=p.n+p.g;
    }
    const footer=71;
    batches.push({start:at,bytes:footer,jobs:[]});
    const seen=batches.flatMap(o=>o.jobs);
    if(seen.length!==seq.length)throw Error("missing page");
    let expect=0;
    for(const [i,q] of seq.entries()){
      if(seen[i].offset!==expect+q.g||seen[i].n!==q.n||seen[i].w!==q.w)throw Error("reordered page");
      expect+=q.n+q.g;
    }
    let exact=0;
    for(const b of batches){
      if(b.start!==exact)throw Error("file hash coverage split");
      exact+=b.bytes;
      if(b.bytes>qmax&&b.jobs.length!==1)throw Error("oversize must stand alone");
    }
    if(exact!==expect+footer)throw Error("hash tail missing");
    return [batches,exact];
  }
  function measure(batches,bandwidth,slots){
    const coreFinish=[0,0,0,0],end=[];
    const spans=[];
    let serial=0,bytes=0;
    for(const [i,b] of batches.entries()){
      const start=Math.max(serial,i>=slots?end[i-slots]:0);
      serial=start+b.bytes/bandwidth+b.bytes/(128*Ki);
      let release=serial;
      for(const j of b.jobs){
        const p=coreFinish.indexOf(Math.min(...coreFinish));
        coreFinish[p]=Math.max(coreFinish[p],serial)+j.w;
        release=Math.max(release,coreFinish[p]);
      }
      end.push(release);
      spans.push([start,release,b.bytes]);
      bytes+=b.bytes;
    }
    let resident=0,peak=0;
    const points=spans.flatMap(([a,b,n])=>[[a,n],[b,-n]]).sort((a,b)=>a[0]-b[0]||a[1]-b[1]);
    for(const [,d] of points){resident+=d;peak=Math.max(peak,resident);}
    return {ticks:+Math.max(serial,...end).toFixed(3),peak,bytes,batches:batches.length};
  }
  const out=[];
  for(const [name,page] of Object.entries(scenes)){
    for(const width of [256*Ki,1<<20,4<<20]){
      const [b,total]=slabs(page,width);
      for(const bandwidth of [32*Ki,256*Ki]) {
        const model=[1,2,3,4].map(n=>measure(b,bandwidth,n));
        if(model.some(q=>q.bytes!==total))throw Error("read count differs");
        out.push({name,width,bandwidth,model});
      }
    }
  }
  return out;
};
console.log(JSON.stringify(model(),null,2));
