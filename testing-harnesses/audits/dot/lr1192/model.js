'use strict';
const sizes=[100000,180000,1600,88000,420000,87000,120000,4200,6000,16000,37000,90000,71000,280000,51000,405000];
const object=new Map(sizes.map((n,i)=>[i,{s:n,d:Math.round(n*(i%3===0?.78:1.05)),head:220+(i%5)*70}]));
const cases={same:[],oneSmall:[2],oneLarge:[4],mixed:[2,4,7,12,14],all:[...object.keys()],unknownAndMiss:[2,15]};
const sum=(v,f)=>v.reduce((a,x)=>a+f(x),0);
const fullSrc=sum([...object.values()],x=>x.s),fullDst=sum([...object.values()],x=>x.d),summary=sum([...object.values()],x=>x.head);
function wave(a,b,rt,up,other,shared){
 if (a===0&&b===0)return 0;
 if(shared) return rt+(a+b)*8/(Math.min(up,other)*1000);
 return rt+Math.max(a*8/(up*1000),b*8/(other*1000));
}
function run(rt,S,D,name,shared){
 const ids=cases[name];const fetch=sum(ids,x=>object.get(x).s);
 const baseline=wave(fullSrc,fullDst,rt,S,D,shared);
 const destOnly=wave(fullSrc,summary,rt,S,D,shared);
 const both=wave(summary,summary,rt,S,D,shared)+wave(fetch,0,rt,S,D,shared);
 if(destOnly>baseline+.0001)throw Error("same-round invalid model");
 return {rt,srcMbit:S,dstMbit:D,ledger:shared?"shared-min-ceiling":"parallel-links",case:name,itemsNeedingDetail:ids.length,
 baselineBytes:fullSrc+fullDst,dstOnlyBytes:fullSrc+summary,bothBytes:2*summary+fetch,
 baselineMs:baseline,dstOnlyMs:destOnly,bothMs:both};
}
for(const rt of [1,5,25,80])for(const [s,d] of [[100,100],[400,400],[1000,1000],[1000,100],[100,1000]])for(const name of Object.keys(cases))for(const shared of [false,true])console.log(JSON.stringify(run(rt,s,d,name,shared)));
