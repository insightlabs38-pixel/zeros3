"use strict";
const sizes=[3,12,5,8,9,4,10,6,7];
const c0=f=>sizes.map((n,i)=>{const dead=i?1+(i*3+f*2)%(n-1):n;
 return {i,src:n*8260+80,wr:dead===n?0:(n-dead)*8288+80,gain:dead*8260};
}).filter(x=>x.wr>0).sort((a,b)=>b.gain/b.src-a.gain/a.src||b.gain-a.gain);
const sums=ls=>ls.reduce((s,p)=>({src:s.src+p.src,wr:s.wr+p.wr,gain:s.gain+p.gain}),{src:0,wr:0,gain:0});
const take=(items,key,limit)=>{let n=0;return items.filter(p=>{if(n+p[key]>limit)return false;n+=p[key];return true})};
function exact(items,maxSrc,maxWr,stock){
 let best=stock;
 function visit(j,src,wr,gain,sel){
  if(j===items.length){if(gain>sums(best).gain)best=sel;return}
  visit(j+1,src,wr,gain,sel);
  const x=items[j];
  if(src+x.src<=maxSrc&&wr+x.wr<=maxWr)visit(j+1,src+x.src,wr+x.wr,gain+x.gain,[...sel,x]);
 }
 visit(0,0,0,0,[]);return best
}
const receipts=[];
for(const f of [0,1]){
 const items=c0(f);
 for(const budget of [80,88,112,152].map(x=>x*1024)){
  const stock=take(items,"src",budget);
  const bounded=exact(items,budget,sums(stock).wr,stock);
  receipts.push({f,budget,stock:sums(stock),bounded:sums(bounded)});
 }
}
const results=[];
for(const f of [0,1])for(let budget=64<<10;budget<=160<<10;budget+=4096){
 const items=c0(f);
 const stock=take(items,"src",budget);
 const bounded=exact(items,budget,sums(stock).wr,stock);
 for(let cap=4096;cap<=96<<10;cap+=4096){
  const baseline=take(stock,"wr",cap), after=take(bounded,"wr",cap);
  const guarded=exact(items,budget,Math.min(sums(baseline).wr,cap),baseline);
  const price=sums(after).gain-sums(baseline).gain;
  if(sums(guarded).gain<sums(baseline).gain||sums(guarded).wr>sums(baseline).wr)throw Error("guard failed");
  results.push({f,budget,cap,stock:sums(baseline),bounded:sums(after),guarded:sums(guarded),price});
 }
}
console.log(JSON.stringify({receipts,count:results.length,worse:results.filter(x=>x.price<0).length,better:results.filter(x=>x.price>0).length,guardedBetter:results.filter(x=>x.guarded.gain>x.stock.gain).length,loss:results.reduce((a,b)=>a.price<b.price?a:b)},null,2));

