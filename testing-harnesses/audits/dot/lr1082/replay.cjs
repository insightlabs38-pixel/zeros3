const fs=require("node:fs");
const run=(p=>{
const spans=p.disjoint;
const rows=[];
for(let mask=0;mask<(1<<(spans.length-1));mask++){
 let a=spans[0][0], seg=[];
 for(let i=1;i<spans.length;i++)if(mask&(1<<(i-1))){
  seg.push([a,spans[i-1][1]]);a=spans[i][0];
 }
 seg.push([a,spans.at(-1)[1]]);
 rows.push({requests:seg.length,bytes:seg.reduce((s,[a,b])=>s+b-a,0),seg});
}
const frontier=[];
for(let n=1;n<=spans.length;n++){
 const best=rows.filter(r=>r.requests===n).sort((a,b)=>a.bytes-b.bytes)[0];
 const gaps=spans.slice(1).map((s,i)=>s[0]-spans[i][1]).sort((a,b)=>a-b);
 if(best.bytes!==spans.reduce((s,[a,b])=>s+b-a,0)+gaps.slice(0,spans.length-n).reduce((a,b)=>a+b,0))throw Error("oracle mismatch");
 frontier.push(best);
}
const sensitivity=[];
for(const workers of [1,2,4,8])for(const bw of [12.5e6,100e6,1e9])for(const rtt of [0.5,5,25,100]){
 function score(x){return Math.ceil(x.requests/workers)*rtt+x.bytes/bw*1000}
 const best=frontier.map(x=>({...x,ms:score(x)})).sort((a,b)=>a.ms-b.ms)[0];
 sensitivity.push({workers,bw,rtt,best});
}
return {frontier,sensitivity,serialBreakEvenPerExtraRequest:(p.current_fetched-p.measured_useful_span_bytes)/(spans.length-1)};
});
console.log(JSON.stringify(run(JSON.parse(fs.readFileSync(process.argv[2],"utf8"))),null,2));
