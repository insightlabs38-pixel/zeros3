const n=200, raw=17662, projected=444, cap=16<<20;
const window=size=>Math.max(1,Math.floor((cap-1024)/(size+64)));
const phases=[
 ['migration_then_warm',[0,0,.9,.9,.95,1,.95,.9,1,.95,.95,.95]],
 ['alternating',[1,0,1,0,1,0,1,0,1,0,1,0]],
 ['stable_mixed',[.8,.8,.8,.8,.8,.8,.8,.8,.8,.8,.8,.8]],
 ['cluster_shift',[1,.95,.9,1,.1,0,.25,.95,.95,.85,.2,1]],
];
for(const [name,waves] of phases)for(const mbps of [100,1000,10000])for(const rtt of [.2,20,100]){
 const rows=[];
 for(const kind of ['never','always','history','offline_lower_bound']){
  let time=0,bodyBytes=0,requests=0,projectedWaves=0,streak=0;
  for(let i=0;i<waves.length;i++){
   const equal=waves[i],rest=Math.round(n*(1-equal));
   const fullBody=n*raw, fullReq=Math.ceil(n/window(raw));
   const projectedBody=n*projected+rest*raw, projectedReq=Math.ceil(n/window(projected))+Math.ceil(rest/window(raw));
   const ms=(bytes,req)=>bytes/((mbps*1000000)/8)*1000+req*rtt;
   const use=kind==='always'||kind==='history'&&streak>=2||kind==='offline_lower_bound'&&ms(projectedBody,projectedReq)<ms(fullBody,fullReq);
   const bytes=use?projectedBody:fullBody, req=use?projectedReq:fullReq;
   time+=ms(bytes,req);bodyBytes+=bytes;requests+=req;projectedWaves+=+use;
   if(equal>=.85)streak++;else streak=0;
  }
  rows.push({kind,time_ms:+time.toFixed(1),bodyBytes,requests,projectedWaves});
 }
 console.log(JSON.stringify({name,mbps,rtt,rows}));
}
