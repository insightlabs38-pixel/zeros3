const out = 
(() => {
"use strict";
const sizes=[24576,6144,6144,6144], all=(1<<sizes.length)-1;
const times=[0,1,3,8];
function bytes(mask) {
  let p=0,n=0;
  for(let i=0;i<sizes.length;i++) if(mask&(1<<i)){p+=sizes[i];n++;}
  return p+(n>1?96+128*n:0);
}
function run(exp,headroom,price,policy) {
  function go(j,mask) {
    if(j===times.length-1) return {value:0,area:0,copy:0,rewrites:0,peak:bytes(mask)};
    let live=0;
    for(let i=0;i<exp.length;i++) if(exp[i]>j) live|=1<<i;
    if(live&~mask) throw Error("lost live member");
    if(!live) mask=0;
    function choice(rewrite) {
      const to=rewrite?live:mask, copy=rewrite?bytes(to):0;
      const q=go(j+1,to), area=(times[j+1]-times[j])*bytes(to)+q.area;
      const copying=copy+q.copy;
      return {value:area+price*copying,area,copy:copying,rewrites:Number(rewrite)+q.rewrites,peak:Math.max(q.peak,bytes(mask)+copy)};
    }
    const keep=choice(false);
    const feasible=live&&live!==mask&&bytes(live)<=headroom;
    if(!feasible||policy==="never") return keep;
    if(policy==="half") return bytes(live)*2<=bytes(mask)?choice(true):keep;
    const replace=choice(true); return replace.value<keep.value?replace:keep;
  }
  return go(0,all);
}

function brute(exp,headroom,price) {
  let best=Infinity;
  for(let choices=0;choices<8;choices++){
    let mask=all,score=0;
    for(let j=0;j<3;j++){
      let live=0;
      exp.forEach((e,i)=>{if(e>j)live|=1<<i;});
      if(live===0)mask=0;
      if(choices&(1<<j)){
        if(!live||live===mask||bytes(live)>headroom){score=Infinity;break;}
        mask=live;score+=price*bytes(mask);
      }
      score+=bytes(mask)*(times[j+1]-times[j]);
    }
    best=Math.min(best,score);
  }
  return best;
}
let cases=0,lower=0,halfHurts=0,halfMisses=0,capEliminates=0,check=[];
for(let i=0;i<81;i++){
  let x=i, exp=[];
  for(let c=0;c<4;c++){exp.push((x%3)+1);x=Math.floor(x/3);}
  for(const price of [.5,2,5]) for(const limit of [0,12000,24000,60000]){
    const p=run(exp,limit,price,"never"),h=run(exp,limit,price,"half"),o=run(exp,limit,price,"best");
    if(o.value>Math.min(p.value,h.value)||Math.max(o.peak,h.peak)>bytes(all)+limit) throw Error("oracle or peak");
    if(!limit&&(o.copy||h.copy||p.value!==o.value)) throw Error("zero headroom");
    if(brute(exp,limit,price)!==o.value) throw Error("independent decision masks disagree");
    cases++; lower+=o.value<p.value; halfHurts+=h.value>p.value; halfMisses+=o.value<h.value;
    capEliminates+=(!o.copy&&run(exp,60000,price,"best").copy>0);
  }
}
for(const exp of [[1,3,3,3],[2,3,3,3],[3,1,1,1],[3,2,2,2]])for(const headroom of [12000,60000]){
 check.push({exp,headroom,never:run(exp,headroom,2,"never"),half:run(exp,headroom,2,"half"),oracle:run(exp,headroom,2,"best")});
}
return {cases,lower,halfHurts,halfMisses,capEliminates,check};
})();
console.log(JSON.stringify(out,null,2));
