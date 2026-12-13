// LR780: prefetch planning capacity and Pareto upper bound. Node.js >=20.
const page = 16*1024
const cases = {
  contiguous:[[0,8],[8,10],[10,12]],
  tightSparse:[[0,1],[3,4],[5,6]],
  bridgedClusters:[[0,2],[3,4],[11,13],[15,16],[24,25],[28,29]],
  clusteredCold:[[0,3],[4,6],[9,12],[20,21],[28,35],[42,43],[55,56]],
  distributed:[[0,1],[17,18],[22,23],[38,39],[62,63],[69,70],[85,86]],
  rangeCrossing:[[0,4],[2,6],[7,9],[10,11],[12,13],[16,22],[23,28]],
}
const profiles = [
  {name:'local', rtt:1, mbps:1000},
  {name:'edge', rtt:12, mbps:100},
  {name:'wan', rtt:60, mbps:20},
]
function merge(rows,gap) {
  const merged=[]
  for(const [l,h] of rows) {
    const p=merged.at(-1)
    if(p&&l-p[1]<=gap)p[1]=Math.max(p[1],h)
    else merged.push([l,h])
  }
  return merged
}
const pages=(a)=>a.reduce((x,[l,h])=>x+h-l,0)
function prefix(rows,cap,keepGoing=false) {
  const out=[]
  for(const x of rows){
    const n=x[1]-x[0]
    if(n>cap){if(!keepGoing)break;continue}
    cap-=n;out.push(x)
  }
  return out
}
function score(rows,wanted,p,workers) {
  const costs=rows.map(([l,h])=>p.rtt+1000*(h-l)*page/(p.mbps*125000))
  let coverage=0
  for(const [l,h] of wanted) for(const [a,b] of rows) coverage+=Math.max(0,Math.min(h,b)-Math.max(l,a))
  const total=costs.reduce((a,b)=>a+b,0)
  const longest=Math.max(0,...costs)
  return {pages:pages(rows),gets:rows.length,coverage,cost:+(total/workers+(1-1/workers)*longest).toFixed(6)}
}
function oracle(rows,cap,limit,p,workers) {
  let best=null
  for(let mask=0;mask<(1<<Math.max(0,rows.length-1));mask++) {
    const out=[rows[0].slice()]
    for(let i=1;i<rows.length;i++){
      if(mask&(1<<(i-1)))out.push(rows[i].slice());else out.at(-1)[1]=rows[i][1]
    }
    if(out.length>limit||pages(out)>cap)continue
    const v=score(out,rows,p,workers)
    if(v.coverage!==pages(rows))throw Error('oracle lost requested pages')
    if(!best||v.cost<best.cost||v.cost===best.cost&&v.pages<best.pages)best=v
  }
  return best
}
const out=[]
for(const [name,intervals] of Object.entries(cases)){
  const need=merge(intervals,0)
  for(const p of profiles)for(const workers of [1,2,6])for(const slack of [0,2,10,40]){
    const budget=pages(need)+slack
    // DF23 gap rule with an evidenced profile rather than adaptive warmup.
    const g=Math.min(64,Math.max(1,Math.floor(p.rtt*p.mbps*125/(4*page))))
    const merged=merge(intervals,g)
    const stock=score(prefix(merged,budget),need,p,workers)
    const fit=score(prefix(pages(merged)>budget?need:merged,budget,true),need,p,workers)
    if(fit.coverage!==pages(need)||fit.pages>budget)throw Error('candidate could not cover feasible demand')
    const opt=oracle(need,budget,need.length,p,workers)
    if(!opt||opt.cost>fit.cost+0.000001)throw Error('unbounded oracle worse than candidate')
    const fourGET=oracle(need,budget,4,p,workers)
    out.push({name,profile:p.name,workers,slack,minDemandPages:pages(need),budget,g,stock,fit,opt,fourGET})
  }
}
const full=out.filter(x=>x.stock.coverage===x.minDemandPages);
const des={
  cases:out.length,stockCoverageMisses:out.length-full.length,fitCoverageMisses:0,
  stockCompleteSlowerVsFit:full.filter(x=>x.stock.cost>x.fit.cost+0.000001).length,
  strictOracleWins:out.filter(x=>x.fit.cost>x.opt.cost+0.000001).length,
  strictOracleWinAtMost10Percent:out.filter(x=>x.fit.cost>x.opt.cost+0.000001&&x.fit.cost<=1.1*x.opt.cost).length,
  limitingTo4MakesFullPlanImpossible:out.filter(x=>!x.fourGET).length,
  maxFitOracleRatio:Math.max(...out.map(x=>x.fit.cost/x.opt.cost))
}
for(const row of out)console.log(JSON.stringify(row))
console.log(JSON.stringify({summary:des}))

