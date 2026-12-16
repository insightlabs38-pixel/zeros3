
function footerLayoutStudy(){
  const Ki=1024, maxWidth=64*Ki;
  const corpus=[61230,61359,136125,178748];
  const profiles={
    small:{suffix4:8,suffix16:8,suffix32:2,suffix64:2,head:1,cross:1,whole:1},
    mixed:{suffix4:2,suffix16:4,suffix32:4,suffix64:6,head:1,cross:1,whole:3},
    full:{suffix4:1,suffix16:1,suffix32:1,suffix64:1,head:1,cross:1,whole:12}
  };
  const scopes=(n)=>({
    suffix4:[Math.max(0,n+8-4*Ki),n],suffix16:[Math.max(0,n+8-16*Ki),n],
    suffix32:[Math.max(0,n+8-32*Ki),n],suffix64:[Math.max(0,n+8-64*Ki),n],
    head:[0,Math.min(512,n)],cross:[16*Ki-32,Math.min(n,16*Ki+32)],whole:[0,n]
  });
  const edges=(n)=>{
    const a=new Set([0,n]);
    for(const pair of Object.values(scopes(n))) for(const x of pair)if(x>0&&x<n)a.add(x);
    for(const w of [4,8,16,32,48,64].map(x=>x*Ki))
      for(let x=w;x<n;x+=w){a.add(x);a.add(n-x)}
    return [...a].sort((x,y)=>x-y);
  };
  const count=(cuts,spans,p)=>{
    let out={bytes:0,frames:0,scopes:{}};
    for(const [k,[a,b]] of Object.entries(spans)){
      let bytes=0, frames=0;
      for(let j=1;j<cuts.length;j++) if(cuts[j-1]<b&&cuts[j]>a){frames++;bytes+=cuts[j]-cuts[j-1]}
      out.bytes+=p[k]*bytes;out.frames+=p[k]*frames;out.scopes[k]=[bytes,frames];
    }
    return out;
  };
  const cost=(m,penalty,descriptor,parts)=>m.bytes+penalty*m.frames+descriptor*parts;
  const opt=(xs,q,p,limit,penalty,descriptor,width,minWidth=1)=>{
    const dp=Array.from({length:limit+1},()=>Array(xs.length).fill(null));
    dp[0][0]={cost:0,cuts:[0]};
    for(let k=1;k<=limit;k++)for(let i=1;i<xs.length;i++)
      for(let j=i-1;j>=0&&xs[i]-xs[j]<=width;j--){
        if(!dp[k-1][j] || xs[i]-xs[j]<minWidth)continue;
        const v=dp[k-1][j].cost+cost(count([xs[j],xs[i]],q,p),penalty,descriptor,1);
        if(!dp[k][i]||v<dp[k][i].cost)dp[k][i]={cost:v,cuts:[...dp[k-1][j].cuts,xs[i]]};
      }
    const answer=dp.map(x=>x.at(-1)).filter(Boolean).sort((a,b)=>a.cost-b.cost||a.cuts.length-b.cuts.length)[0];
    if(!answer)throw Error("no covering partition");
    if(answer.cost!==cost(count(answer.cuts,q,p),penalty,descriptor,answer.cuts.length-1))throw Error("price mismatch");
    return answer;
  };
  const align=(n,width)=>{
    const a=[0,n];
    for(let x=n-width;x>0;x-=width)a.push(x);
    return a.sort((x,y)=>x-y);
  };
  const ladder=(n)=>{
    const a=new Set([0,n]);
    for(const w of [16*Ki,64*Ki])if(n>w)a.add(n-w);
    for(let x=n-128*Ki;x>0;x-=64*Ki)a.add(x);
    return [...a].sort((x,y)=>x-y);
  };
  let brute=0;
  for(let seed=1;seed<=14;seed++){
    const xs=[0,3,7,10,14,19,25].map(x=>x*100),q={whole:[0,2500],tail:[1400,2500],head:[0,500]};
    const p={whole:seed%4+1,tail:seed%7+1,head:seed%9+1},wid=1100,l=5,pen=seed*105,desc=17;
    for(const lower of [1,400]) {
    const a=opt(xs,q,p,l,pen,desc,wid,lower);
    let truth=Infinity;
    for(let bits=0;bits<1<<(xs.length-2);bits++){
      const c=[xs[0],...xs.slice(1,-1).filter((_,i)=>bits&(1<<i)),xs.at(-1)];
      if(c.length-1>l||c.some((v,i)=>i&&(v-c[i-1]>wid||v-c[i-1]<lower)))continue;
      truth=Math.min(truth,cost(count(c,q,p),pen,desc,c.length-1));
    }
    if(truth!==a.cost)throw Error("brute graph mismatch");
    brute++;
    }
  }
  const records=[];
  for(const footer of corpus){
    const n=footer-8,q=scopes(n),xs=edges(n);
    for(const [profile,p] of Object.entries(profiles))for(const k of [0,4096,16384]){
      const desc=96;
      const shape={unsplit:[0,n],end16:align(n,16*Ki),end64:align(n,64*Ki),ladder:ladder(n),
                   guarded:opt(xs,q,p,12,k,desc,maxWidth,4*Ki-8).cuts,best:opt(xs,q,p,12,k,desc,maxWidth).cuts};
      const by={};
      for(const [label,cuts] of Object.entries(shape)) {
        const m=count(cuts,q,p);
        by[label]={price:cost(m,k,desc,cuts.length-1),parts:cuts.length-1,
                   tail:cuts.slice(1).map((b,i)=>b-cuts[i]).reverse(),...m};
      }
      records.push({footer,profile,penalty:k,geometricCandidates:xs.length,by});
    }
  }
  return {brute,records};
}

console.log(JSON.stringify(footerLayoutStudy()));
