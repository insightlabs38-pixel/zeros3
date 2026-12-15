/* Deterministic sufficient-condition model; run via Node or call ma3353() in V8. */
function ma3353() {
  // Each reachable duration has the cheapest known symbol sequence;
  // ignore actual DEFLATE run contents: this only relaxes the bound.
  const n=316, dp=Array(n+1).fill(Infinity);
  dp[0]=0;
  const runs=[[1,1,1],[3,6,3],[3,10,4],[11,138,8]];
  let minMeta=Infinity;
  for(let i=1;i<=n;i++){
    for(const [lo,hi,bits] of runs)for(let k=lo;k<=Math.min(i,hi);k++)
      dp[i]=Math.min(dp[i],dp[i-k]+bits);
    if(i>=259){
      if(dp[i]<Math.ceil(i*8/138))throw Error("invalid metadata lower bound");
      minMeta=Math.min(minMeta,dp[i]);
    }
  }
  function entropyLower(a){
    a=a.filter(x=>x>0);
    const total=a.reduce((s,x)=>s+x,0);
    return a.length>2?2*total-Math.max(...a):total;
  }
  function unconstrained(a){
    a=a.filter(x=>x>0);
    if(a.length<2)return a[0]||0;
    let cost=0;
    while(a.length>1){
      a.sort((a,b)=>a-b);
      const sum=a.shift()+a.shift();
      cost+=sum;a.push(sum);
    }
    return cost;
  }
  let histories=0;
  function walk(a){
    if(entropyLower(a)>unconstrained(a))throw Error("lower bound too high");
    histories++;
    if(a.length===7)return;
    for(let f=0;f<5;f++)walk([...a,f]);
  }
  walk([]);
  return {metadataLayouts:n-259+1,minMetadataBits:minMeta,frequencyHistories:histories};
}
if(typeof module!=="undefined")console.log(JSON.stringify(ma3353(),null,2));
