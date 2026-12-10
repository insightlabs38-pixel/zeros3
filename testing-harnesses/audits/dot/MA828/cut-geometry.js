const variants=[
 {name:"ordinary",blocks:512,reps:1,skip:0,step:3553},
 {name:"frame-rich",blocks:16,reps:64,skip:13,step:61017},
 {name:"skip-frontier",blocks:1,reps:6,skip:660,step:112417},
 {name:"skip-tail",blocks:206,reps:1,skip:3072,step:12539}
];
const lower=(arr,fn)=>{let i=0,j=arr.length;while(i<j){const m=(i+j)>>>1;if(fn(arr[m]))j=m;else i=m+1}return i};
function trace(v){
 let pos=0;const segs=[];const rs=[];
 for(let f=0;f<v.reps;f++){
  segs.push({o:pos,b:false});pos+=8;
  for(let i=0;i<v.blocks;i++){segs.push({o:pos,b:true});rs.push(pos);pos+=v.step+((i*17+f*9)%79)}
  segs.push({o:pos,b:false});pos+=4;
  for(let i=0;i<v.skip;i++){segs.push({o:pos,b:false});pos+=17+((i*13)%23)}
 }
 let rn=173654,totalChecks=0,nonempty=0,skipMax=0,cutsTotal=0;
 const random=()=>{rn=(Math.imul(rn,1664525)+1013904223)>>>0;return rn};
 const plan=(off,n,min,weights,old)=>{
  if(n<2*min)return [off,off+n];
  const target=Math.min(Math.max(Math.floor(n/(2*weights)),min),4<<20); const result=[off]; let scans=0;
  for(let next=off+target;;){
   let at=-1;
   if(old){const i=lower(rs,x=>x>=next);if(i<rs.length)at=rs[i];}
   else {let i=lower(segs,x=>x.o>=next);while(i<segs.length&&!segs[i].b){i++;scans++;}if(i<segs.length)at=segs[i].o;}
   if(at<0||at>=off+n-min/2)break;
   result.push(at);next=at+target;
  }
  result.push(off+n);skipMax=Math.max(skipMax,scans);
  return result;
 };
 for(let i=0;i<6000;i++){
  const off=random()%pos,n=1+(random()%(pos-off)),min=[16384,131072,524288][random()%3],workers=2+(random()%3);
  const a=plan(off,n,min,workers,true),b=plan(off,n,min,workers,false);
  if(a.join(",")!==b.join(","))throw Error("cut mismatch "+v.name);
  totalChecks++;if(a.length>2){nonempty++;cutsTotal+=a.length-2}
 }
 return {shape:v.name,segs:segs.length,blocks:rs.length,totalChecks,parallelChecks:nonempty,interiorCuts:cutsTotal,maxSkippedMetadataPerRequest:skipMax};
}
const output=variants.map(trace);
console.log(JSON.stringify(output,null,2));
