// Exact geometry only: independently bounded helper response length and total extra bytes.
const assert = require('node:assert/strict');
const maxProofs = 64;
function normalize(raw, memberBytes) {
  assert(Number.isSafeInteger(memberBytes) && memberBytes > 0);
  assert(raw.length > 0 && raw.length <= maxProofs);
  const merged = [];
  for (const [lo,hi] of [...raw].sort(([a,b],[c,d]) => a-c || b-d)) {
    assert(Number.isSafeInteger(lo) && Number.isSafeInteger(hi) && lo >= 0 && lo < hi && hi <= memberBytes);
    const p = merged.at(-1);
    if (p && lo < p[1]) p[1] = Math.max(p[1], hi); // retain touching cut points
    else merged.push([lo,hi]);
  }
  return merged;
}
function solve(raw,member,cap,extra,helpers) {
  for (const v of [cap,extra,helpers]) assert(Number.isSafeInteger(v) && v >= 0);
  assert(helpers>0 && cap>0 && Number.isSafeInteger(member*helpers));
  const a=normalize(raw,member), n=a.length, dma=[0];
  for (const [lo,hi] of a) dma.push(dma.at(-1)+hi-lo);
  const cost=Array.from({length:n+1},()=>Array(n+1).fill(Infinity));
  const prev=Array.from({length:n+1},()=>Array(n+1).fill(-1));
  cost[0][0]=0;
  for (let end=1;end<=n;end++) for (let start=end-1;start>=0;start--) {
    const len=a[end-1][1]-a[start][0];
    if (len>cap) break;
    for (let k=1;k<=end;k++) {
      const c=cost[start][k-1]+len;
      if (c<cost[end][k]) {cost[end][k]=c;prev[end][k]=start;}
    }
  }
  for (let k=1;k<=n;k++) {
    const c=cost[n][k], over=(c-dma[n])*helpers;
    if (!Number.isFinite(c)||over>extra) continue;
    const windows=[];
    for (let end=n, i=k;i>0;i--) {
      const p=prev[end][i];
      windows.push([a[p][0],a[end-1][1]]); end=p;
    }
    return {gets:k*helpers, bytes:c*helpers, extra:over, windows:windows.reverse()};
  }
  return null; // no admissible grouping; caller keeps the baseline
}
function exhaustive(raw, member, cap, extra, helpers) {
  const a=normalize(raw,member), exact=a.reduce((s,[l,h])=>s+h-l,0);
  let best=null;
  for(let cut=0;cut<1<<(a.length-1);cut++){
    let at=a[0][0], count=0, bytes=0, limit=0;
    for(let i=0;i<a.length;i++) if(i===a.length-1 || cut>>i&1){
      const len=a[i][1]-at; ++count; bytes+=len;limit=Math.max(limit,len);
      if (i+1<a.length) at=a[i+1][0];
    }
    if(limit>cap||(bytes-exact)*helpers>extra)continue;
    const pair=[count*helpers,bytes*helpers];
    if(!best||pair[0]<best[0]||pair[0]===best[0]&&pair[1]<best[1])best=pair;
  }
  return best;
}
if(require.main===module){
  let seed=0x79a22fcd;
  const rand=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return (seed>>>11)%n;};
  let checks=0;
  for(let i=0;i<8192;i++){
    const a=Array.from({length:rand(10)+1},()=>{const l=rand(110);return [l,l+rand(12)+1]});
    const cap=rand(67)+1,extra=rand(211),helper=rand(8)+1;
    const got=solve(a,128,cap,extra,helper);
    assert.deepEqual(got&&[got.gets,got.bytes],exhaustive(a,128,cap,extra,helper));
    if(got) assert(got.windows.every(([l,h])=>h-l<=cap) && got.extra<=extra);
    checks++;
  }
  const shape=JSON.parse(require('node:fs').readFileSync(process.argv[2],'utf8'));
  const rows=[];
  for(const [name,a] of Object.entries(shape)) for(const cap of [32768,65536,131072,262144])
    for(const extra of [0,256,8192,65536,262144]) rows.push({name,cap,extra,result:solve(a,1048576,cap,extra,8)});
  console.log(JSON.stringify({checks,rows},null,2));
}
module.exports={solve};
