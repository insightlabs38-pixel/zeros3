console.log(JSON.stringify((function(){
// LR1220: synthetic byte-week accounting; no provider bill replay.
const minBytes=128*1024, done=[];
const sizes=[8,32,64,96,120,127,128,129,160,192,256,512,1024,8192].map(x=>x*1024);
const ages=[0,1,6,7,14,29,30,31,60,90,91,180,364];
const profiles=[
 {name:"free-requests",storage:.02,read:0,get:0,put:0,min:0},
 {name:"small-req",storage:.02,read:0,get:.0001,put:.0002,min:30},
 {name:"ia-shape",storage:.0125,read:.01,get:.001,put:.01,min:30},
 {name:"archive-shape",storage:.004,read:.03,get:.01,put:.02,min:90},
];
const H=a=>Math.min(52,Math.max(a/7,1));
function cost(p,live){
 const w=p.storage/1e9*7/30.4375;
 return 2*p.read/1e9/w*live+(3*p.get+2*p.put)/1000/w;
}
function decision(p,s,l,a,min,exactHorizon){
 const old=Math.max(s,min),next=Math.max(l,min),h=H(a),rem=Math.max(0,p.min/7-a/7),fee=cost(p,l);
 if(exactHorizon)return old*Math.max(h,rem)>old*rem+next*Math.max(h,p.min/7)+fee;
 return (old-next)*h>old*rem+fee;
}
let totals=[];
for(const p of profiles){
 let counts={name:p.name,cases:0,stock:0,floorSized:0,minBoth:0,floorReversed:0,extraMinReversed:0,onlyLargeFloorReversals:0,subfloorReversals:0};
 for(const s of sizes)for(let pct=1;pct<100;pct++)
 for(const a of ages){
   const l=Math.floor(s*pct/100);
   const stock=decision(p,s,l,a,0,false);
   const floor=decision(p,s,l,a,minBytes,false);
   const mins=decision(p,s,l,a,minBytes,true);
   counts.cases++;
   if(stock)counts.stock++;
   if(floor)counts.floorSized++;
   if(mins)counts.minBoth++;
   if(stock&&!floor){
     counts.floorReversed++;
     if(s<=minBytes)counts.subfloorReversals++;
     else counts.onlyLargeFloorReversals++;
     if(done.length<10)done.push({profile:p.name,size:s,live:l,ageDays:a});
   }
   if(floor&&!mins)counts.extraMinReversed++;
   if(floor&&!stock)throw Error("adding a floor unexpectedly helps same-degree one-object rewrite");
 }
 totals.push(counts);
}
// Same provider floor can favor verified coalescing, not singleton repack.
const siblings=Array.from({length:8},()=>({size:96*1024,live:8*1024}));
const before=siblings.reduce((n,e)=>n+Math.max(minBytes,e.size),0);
const isolated=siblings.reduce((n,e)=>n+Math.max(minBytes,e.live),0);
const bundled=Math.max(minBytes,siblings.reduce((n,e)=>n+e.live,0));
return {minBytes,totals,examples:done,siblings:{before,isolated,bundled}};

})(),null,2));
