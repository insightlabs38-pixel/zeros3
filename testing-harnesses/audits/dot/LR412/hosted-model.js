// Standalone model: node hosted-model.js. Charges and warm parse costs come from LR410/raw/native.log.
const roots=[{"id":0,"c":1470440,"p":2396166},{"id":1,"c":1470440,"p":1701250},{"id":2,"c":46472,"p":37833},{"id":3,"c":26992,"p":15916},{"id":4,"c":26992,"p":45500},{"id":5,"c":57904,"p":48166},{"id":6,"c":7168,"p":26666}];
const simulate=(roots)=>{
const data=roots.map((r,i)=>({...r,segments:[3458,3458,92,47,47,110,10][i]}));
for(let i=roots.length;i<144;i++)data[i]={...data[i%roots.length],id:i};
const budget=2*1024*1024;
function score(trace,kind,flush=0){
 let retained=new Map(),count=new Map(),times=new Map(),used=0,peak=0,hits=0,avoided=0,missCost=0,evict=0,last=-1,run=0;
 for(const [i,k] of trace.entries()){
   const x=data[k];missCost+=x.p;
   const prior=times.get(k)??-10000;times.set(k,i);
   if(k===last)run++;else {last=k;run=1;}
   if(i&&i%32===0&&kind!=="lru") for(const [j,n] of count)if(n<2)count.delete(j);else count.set(j,n>>1);
   count.set(k,(count.get(k)||0)+1);
   if(retained.has(k)){retained.delete(k);retained.set(k,x);hits++;avoided+=x.p;continue;}
   if(x.c>budget || (kind!=="lru" && count.get(k)<2))continue;
   let need=used+x.c-budget,losers=[];
   for(const [j,a] of retained){if(need<=0)break; need-=a.c;losers.push(j);}
   const takeover=flush>0 && i-prior<=8 && losers.every(j=>prior>(times.get(j)??i) && i-(times.get(j)??i)>=flush);
   if(kind!=="lru" && losers.length && !takeover){
     const value=(j)=>(count.get(j)||0)*(kind==="process"?data[j].p:data[j].segments);
     if(value(k)<=losers.reduce((n,j)=>n+value(j),0))continue;
   }
   for(const j of losers){used-=data[j].c;retained.delete(j);evict++;}
   retained.set(k,x);used+=x.c;peak=Math.max(peak,used);
   if(used>budget)throw Error("over budget");
 }
 return {hits,avoidedPct:100*avoided/missCost,evict,peak};
}
function gen(f,seed){
 let t=seed;
 const draw=()=>{t=(Math.imul(t,1664525)+1013904223)>>>0;return t/4294967296;};
 return Array.from({length:144},(_,j)=>{
   const v=draw(),sample=Math.floor(draw()*roots.length);
   if(f==="one-pass")return j;
   if(f==="uniform") return sample;
   if(f==="hot-pair") return v<.80 ? j%2 : sample;
   if(f==="phase-shift") return v<.82 ? Math.floor(j/48)%2 : sample;
   if(f==="bursts") return v<.75 ? Math.floor(j/(6+seed%6))%2 : sample;
   if(f==="scan-return") return j>=52&&j<96 ? 7+((j-52)%80) : v<.80? j%2:sample;
   return v<.82?0:sample;
 });
}
const fs=["one-pass","uniform","hot-pair","phase-shift","bursts","scan-return","skewed"];
const variants=[["lru",0],["segment",0],["segment",2],["segment",3],["segment",4],["segment",5],["process",0]];
const roll=(a)=>{a=a.sort((x,y)=>x-y);return [a[2],a[Math.floor(a.length/2)],a[a.length-3]].map(v=>+v.toFixed(1));};
return fs.map(f=>({f,results:variants.map(([k,t])=>{const vals=Array.from({length:40},(_,j)=>score(gen(f,7221+j*917),k,t));return [k,t,roll(vals.map(x=>x.avoidedPct)),roll(vals.map(x=>x.evict))];})}));
};
console.log(JSON.stringify(simulate(roots),null,2));
