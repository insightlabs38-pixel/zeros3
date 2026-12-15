const model=function () {
  const modes=[0,64,256,1024],limits=[1024,4096,32768], seeds=[0x1337,0xbeef,0x1badb002];
  function model(stock,limit,stale){
    const q=[],live=new Map();
    let cost=0,ticket=0,head=0,scan=0,sweeps=0,high=0,peakStale=0;
    const trim=()=>{
      if(stock||q.length-head<=2*live.size+stale)return;
      const keep=[];
      for(let i=head;i<q.length;i++){const [k,t]=q[i];scan++;if(live.get(k)?.[1]===t)keep.push(q[i]);}
      q.length=0;for(const x of keep)q.push(x);head=0;sweeps++;
    };
    return {
      get live(){return live},
      go(op,k,w){
        if(op===3){q.length=0;live.clear();head=cost=ticket=0;return;}
        if(op===2){if(live.has(k)){cost-=live.get(k)[0];live.delete(k);trim();}return;}
        if(w>limit/4||(op===1&&live.has(k)))return;
        if(live.has(k)){cost-=live.get(k)[0];live.delete(k);}
        const x=[w,++ticket];live.set(k,x);q.push([k,ticket]);cost+=w;
        while(cost>limit&&head<q.length){
          const [j,t]=q[head++],row=live.get(j);
          if(!row||(!stock&&row[1]!==t))continue;
          live.delete(j);cost-=row[0];
        }
        if(head>2048&&2*head>q.length){q.splice(0,head);head=0;}
        if(op===0)trim();
        high=Math.max(high,q.length-head);
        peakStale=Math.max(peakStale,q.length-head-live.size);
      },
      get result(){return {cost,length:q.length-head,count:live.size,scan,sweeps,high,peakStale}},
    };
  }
  function oracle(limit) {
    const d=new Map();let total=0,i=0;
    return {
      go(op,k,w) {
        if(op===3){d.clear();total=i=0;return;}
        if(op===2){const p=d.get(k);if(p){total-=p[0];d.delete(k);}return;}
        if(w>limit/4||(op===1&&d.has(k)))return;
        if(d.has(k)){total-=d.get(k)[0];d.delete(k);}
        d.set(k,[w,++i]);total+=w;
        while(total>limit){const k=d.keys().next().value;total-=d.get(k)[0];d.delete(k);}
      }, get live(){return d},get cost(){return total},
    };
  }
  const out=[];
  for(const limit of limits){
    for(const seed of seeds){
      let a=seed|0;
      const rand=n=>{a^=a<<13;a^=a>>>17;a^=a<<5;return (a>>>0)%n;};
      const actual=modes.map((stale,i)=>model(i===0,limit,stale));
      const expect=oracle(limit);
      let stockMismatch=0,checks=0;
      for(let i=0;i<12000;i++){
        let op,k,w;
        const band=Math.floor(i/3000);
        if(band===0){op=i%9===0?2:0;k="r/"+(i%16);w=24;}
        else if(band===1){op=rand(9)===0?1:0;k=(op===1?"d/":"r/")+rand(48);w=16+rand(196);}
        else {
          op=rand(12)===0?3:rand(5)===0?2:rand(4)===0?1:0;
          k=(op===1?(i%2?"p/":"d/"):"r/")+rand(80);w=10+rand(320);
        }
        expect.go(op,k,w);
        for(let j=0;j<actual.length;j++){
          const obj=actual[j];obj.go(op,k,w);
          const here=obj.result.cost===expect.cost&&expect.live.size===obj.live.size&&
             [...expect.live].every(([key,val])=>val[1]===obj.live.get(key)?.[1]);
          if(j===0){stockMismatch+=!here;}else{if(!here)throw Error(`${seed}/${limit}/${i}/${j}`);checks++;}
        }
      }
      out.push({seed,limit,checks,stockMismatch,arms:actual.map(v=>v.result)});
    }
  }
  return out;
};
console.log(JSON.stringify(model(),null,2));
