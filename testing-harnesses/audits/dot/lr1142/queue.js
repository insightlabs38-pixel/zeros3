// Virtual replay of the lab gate, not a model of TCP or WAN.
function plan(raw,gap){
 const w=[];
 for(const [lo,hi] of raw){
  if(w.length&&gap>=0&&lo<=w.at(-1)[1]+gap)w.at(-1)[1]=Math.max(w.at(-1)[1],hi);
  else w.push([lo,hi]);
 }
 return w.flatMap(([lo,hi])=>Array(8).fill(hi-lo));
}
function paced(job,workers,latency,bps){
 if(!Number.isInteger(workers)||workers<=0||latency<0||bps<=0)throw Error("invalid gate");
 if(job.length===0)return 0;
 const q=[];
 let shown=0,gate=0,finish=0;
 for(let i=0;i<Math.min(workers,job.length);i++)q.push({i,ready:latency,n:job[shown++]});
 while(q.length){
  q.sort((a,b)=>a.ready-b.ready||a.i-b.i);
  const x=q.shift();
  finish=Math.max(x.ready,gate)+x.n*1000/bps;
  gate=finish;
  if(shown<job.length)q.push({i:x.i,ready:finish+latency,n:job[shown++]});
 }
 return finish;
}
const add=(job,c,ms,bps)=>Math.ceil(job.length/c)*ms+job.reduce((a,b)=>a+b,0)*1000/bps;
function check(){
 const tol=(x,y)=>{if(Math.abs(x-y)>1e-8)throw Error("closed form failed "+x+" vs "+y);};
 let c=0;
 for(const m of [1,3,8])for(const n of [1,2,8,12,96]){
  const job=Array.from({length:n},(_,i)=>3+7919*i%131072);
  tol(paced(job,m,30,Infinity),Math.ceil(n/m)*30);
  tol(paced(job,m,0,1<<26),add(job,m,0,1<<26));
  tol(paced(job,1,3,1<<22),add(job,1,3,1<<22));
  c+=3;
 }
 return c;
}
function run(raw,test){
 const profiles={"near-fast":[1,128<<20],"near-bound":[1,8<<20],"far-fast":[12,128<<20],"far-bound":[12,8<<20]};
 const rows=[];
 let model=0,naive=0,actual=0;
 for(const r of test.focus){
  const [ms,bps]=profiles[r.profile],jobs=plan(raw[r.shape],r.gap);
  if(jobs.length!==r.gets||jobs.reduce((a,b)=>a+b,0)!==r.bytes)throw Error("could not reproduce native geometry");
  const observed=r.median_us/1000;
  const p=paced(jobs,8,ms,bps),n=add(jobs,8,ms,bps);
  model+=Math.abs(observed-p);naive+=Math.abs(observed-n);actual++;
  rows.push({shape:r.shape,profile:r.profile,gap:r.gap,observed_ms:observed,queue_ms:+p.toFixed(3),additive_ms:+n.toFixed(3)});
 }
 return {checks:check(),rows,mean_absolute_ms:{queue:+(model/actual).toFixed(3),additive:+(naive/actual).toFixed(3)}};
}
if(typeof module!=="undefined"){
 module.exports={paced,run};
 if(require.main===module){
  const f=require("node:fs");
  console.log(JSON.stringify(run(JSON.parse(f.readFileSync(process.argv[2])),JSON.parse(f.readFileSync(process.argv[3]))),null,2));
 }
}
