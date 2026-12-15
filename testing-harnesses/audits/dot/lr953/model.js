"use strict";
const K=[19434,35645,35836,24576,86016,122880,176128,237568];
const CAP=256<<10,N=4;
const live=(xs)=>xs.reduce((s,i)=>s+K[i],0);
const masks=Array.from({length:1<<K.length},(_,i)=>i).filter(m=>{const xs=K.map((_,i)=>i).filter(i=>m>>i&1);return xs.length<=N&&live(xs)<=CAP});
const opt=(seq)=>{let states=new Map([[0,0]]);for(const x of seq){const next=new Map();for(const [held,cost] of states){const available=held|1<<x;const total=cost+((held>>x&1)?0:K[x]);for(const m of masks){if((m&available)!==m)continue;const old=next.get(m);if(old===undefined||old>total)next.set(m,total)}}states=next}return Math.min(...states.values())};
const alg=(seq,mode)=>{let held=[],seen=0,bytes=0;for(const x of seq){if(held.includes(x)){held=[x,...held.filter(i=>i!==x)];continue}
bytes+=K[x];let bit=1<<x;if(mode==="second"&&K[x]>CAP/4&&!(seen&bit)){seen|=bit;continue}seen|=bit;
const next=[x];let used=K[x];for(const i of held){if(next.length===N)break;if(used+K[i]>CAP){if(mode==="skip")continue;break}next.push(i);used+=K[i]}held=next;if(held.length>N||live(held)>CAP)throw Error("cap")};return bytes};
function trace(hot,cold,step,rep,flip){let out=[];for(let f=0;f<rep;f++){let h=hot.slice();if(flip)h=h.slice(f%h.length).concat(h.slice(0,f%h.length));for(let i=0;i<h.length;i++){out.push(h[i]);if(cold.length&&(i+f)%step===0)out.push(cold[(i+f)%cold.length])}}return out};
const totals={};
const rows=[];
for(const [a,hot] of [[0,[0,1]],[1,[0,1,2]],[2,[0,1,2,3]],[3,[2,4,7]],[4,[4,5,6]]])for(const [b,cold] of [[0,[]],[1,[4,5]],[2,[6,7]],[3,[3,5,7]]])for(const step of [2,5])for(const rep of [4,9])for(const flip of [0,1]) {
const seq=trace(hot,cold,step,rep,flip), prices=[alg(seq,"head"),alg(seq,"skip"),alg(seq,"second"),opt(seq)]; 
if(prices.some(x=>x<prices[3]))throw Error("offline bound");
rows.push({a,b,step,rep,flip,prices});
}
for(const [name,i] of [["skip",1],["second",2]]){const d=rows.map(r=>r.prices[i]-r.prices[0]);totals[name]={wins:d.filter(x=>x<0).length,losses:d.filter(x=>x>0).length,ties:d.filter(x=>x===0).length,min:Math.min(...d),max:Math.max(...d),witness:rows[d.indexOf(Math.max(...d))]}}
console.log(JSON.stringify({cells:rows.length,totals,stockOracle:rows.filter(x=>x.prices[0]>x.prices[3]).length},null,2));
// Exhaustively test a small variable-size alphabet for the prefix invariant.
function advance(held,x,skip){
 let next=[x],used=K[x];for(const i of held){if(i===x)continue;if(next.length===N)break;if(used+K[i]>CAP){if(skip)continue;break}next.push(i);used+=K[i]}return next
}
let arcs=0, terminals=0;
function dfs(h,s,d){
 if(d===0){terminals++;return}
 for(const x of [0,2,5,7]){
  let nh=advance(h,x,false), ns=advance(s,x,true);
  if(!nh.every((x,i)=>x===ns[i]))throw Error("stock is not a prefix");
  arcs++;dfs(nh,ns,d-1)
 }
}
dfs([],[],8);
console.log(JSON.stringify({arcs,terminals}));

function byteAge(seq,skip,latency){
 let held=[],byteTicks=0,miss=0,peak=0;
 for(let t=0;t<seq.length;t++){
  const x=seq[t];if(!held.includes(x))miss+=K[x];
  held=advance(held,x,skip);
  const cap=live(held);
  peak=Math.max(peak,cap);
  const tick=latency===0?1:((t%7===6)?64:1);
  if(t+1<seq.length)byteTicks+=cap*tick;
 }
 return {byteTicks,miss,peak}
}
const age=[];
for(const r of rows){
 const hot=[[0,1],[0,1,2],[0,1,2,3],[2,4,7],[4,5,6]][r.a];
 const cold=[[],[4,5],[6,7],[3,5,7]][r.b];
 const seq=trace(hot,cold,r.step,r.rep,r.flip);
 for(const pauses of [0,1]){
  const a=byteAge(seq,false,pauses),b=byteAge(seq,true,pauses);
  if(a.miss!==r.prices[0]||b.miss!==r.prices[1])throw Error("mismatched frozen stream");
  age.push({pauses,benefit:a.miss-b.miss,delta:b.byteTicks-a.byteTicks,peak:b.peak-a.peak,a,b});
 }
}
for(const kind of [0,1]){
 const a=age.filter(x=>x.pauses===kind);
 const w=a.reduce((a,b)=>a.delta>b.delta?a:b);
 console.log(JSON.stringify({pauses:kind,positiveAge:a.filter(x=>x.delta>0).length,flatMissPositiveAge:a.filter(x=>x.benefit===0&&x.delta>0).length,peakExtra:Math.max(...a.map(x=>x.peak)),maxWitness:w}));
}

