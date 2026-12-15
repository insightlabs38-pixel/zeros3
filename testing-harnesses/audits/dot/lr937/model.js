const model=function () {
  const K=1<<10;
  const items=Array.from({length:72},(_,i)=>{
    const cls=i<24?"root":i<48?"small":"large";
    const actual=(cls==="root"?24+(i%5)*5:cls==="small"?42+(i%7)*6:216+(i%6)*38)*K;
    return {cls,actual,charge:cls==="root"?actual:Math.floor(actual*(cls==="small"?0.78:0.52)),penalty:cls==="root"?4:cls==="small"?18+i%7:120+(i%6)*48};
  });
  let seed=9327;
  const r=n=>(seed=(Math.imul(seed,1664525)+1013904223)>>>0)%n;
  const stable=[],scanning=[],shifting=[],tiny=[];
  for(let i=0;i<9000;i++){
    stable.push(i%9===0?48+r(2):i%3===0?24+r(6):r(10));
    scanning.push(i%9===0?48+Math.floor(i/9)%24:i%3===0?24+r(6):r(10));
    shifting.push(i<4500?scanning.at(-1):i%4===0?48+12+r(4):i%3===0?24+8+r(8):10+r(12));
    tiny.push(i%4===0?24+r(4):r(16));
  }
  function audit(trace,C,p,penalties) {
    const q=new Map(),g=new Map();
    let actual=0,charged=0,miss=0,parse=0,large=0,over=0,peak=0,admit=0,evict=0,postWarm=0,ghostPeak=0;
    const bump=k=>{
      const prev=g.get(k)??0;g.delete(k);g.set(k,Math.min(3,prev+1));
      if(g.size>24)g.delete(g.keys().next().value);
      ghostPeak=Math.max(ghostPeak,g.size);
      return prev+1;
    };
    for(const [i,k] of trace.entries()){
      const x=items[k],charge=p===0?x.charge:x.actual;
      if(!q.has(k)){
        miss++; if(i>=1000)postWarm++;
        parse+=penalties==="flat"?1:penalties==="invert"?x.cls==="root"?50:8:x.penalty;
        if(x.cls==="large")large++;
        const count=p===2&&charge>C/4&&charge<=C/2?bump(k):0;
        if(charge<=C/4||(p===2&&charge<=C/2&&count===3)){
          q.set(k,charge);g.delete(k);charged+=charge;actual+=x.actual;admit++;
          while(charged>C){
            const e=q.keys().next().value;
            charged-=q.get(e);actual-=items[e].actual;q.delete(e);evict++;
          }
        }
      }
      if(actual>C)over++;
      peak=Math.max(peak,actual);
      if(charged>C||(p!==0&&actual!==charged))throw Error("accounting changed");
      if((i&127)===0){
        let sc=0,sa=0;for(const [z,w] of q){sc+=w;sa+=items[z].actual;}
        if(sc!==charged||sa!==actual)throw Error("independent residency sum");
      }
    }
    return {miss,parse,large,postWarm,admit,evict,peak,over,ghostPeak};
  }
  const rows=[];
  for(const [name,t] of Object.entries({stable,scanning,shifting,tiny})){
    for(const C of [768*K,1152*K,2048*K]){
      for(const weight of ["size-linked","flat","invert"]){
        const counts=[0,1,2].map(p=>audit(t,C,p,weight));
        for(let p=0;p<3;p++){
          if(counts[p].miss!==audit(t,C,p,"flat").miss)throw Error("weight changed policy");
        }
        rows.push({name,C,weight,counts});
      }
    }
  }
  return rows;
};
console.log(JSON.stringify(model(),null,2));
