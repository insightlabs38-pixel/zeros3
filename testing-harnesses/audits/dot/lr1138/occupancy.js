// The finite roster and pack block sizes are the MA4616 ext4 geometry.
const groups=16,width=64,packBytes=24576,looseBytes=4096;
function occupied(live,g=groups,w=width){
 if(!Number.isInteger(live)||live<0||live>g*w)throw Error("bad selected survivor count");
 let p=Array(g+1).fill(0);p[0]=1;
 for(let used=0;used<live;used++){
  const next=Array(g+1).fill(0),left=g*w-used;
  for(let active=0;active<=g;active++){
   if(p[active]===0)continue;
   const open=active*w-used,closed=(g-active)*w;
   next[active]+=p[active]*open/left;
   if(closed)next[active+1]+=p[active]*closed/left;
  }
  p=next;
 }
 return p;
}
function summarize(live,p=occupied(live)){
 const loose=live*looseBytes;
 let expected=0,packedBetter=0,tied=0,meanPacks=0,mass=0;
 for(let a=0;a<p.length;a++){
  const used=a*packBytes;
  expected+=p[a]*used;meanPacks+=p[a]*a;mass+=p[a];
  if(used<loose)packedBetter+=p[a];
  if(used===loose)tied+=p[a];
 }
 if(Math.abs(mass-1)>2e-12)throw Error("mass");
 return {live,loose,meanPacks,expectedRetainedBytes:expected,packedBetter,tied};
}
function validate(){
 let cases=0;
 for(let g=1;g<=5;g++)for(let w=1;w<=3;w++){
  const n=g*w,seen=Array.from({length:n+1},()=>Array(g+1).fill(0));
  for(let mask=0;mask<1<<n;mask++){
   let count=0,flags=0;
   for(let i=0;i<n;i++)if(mask>>i&1){count++;flags|=1<<Math.floor(i/w);}
   let hit=0;for(let x=flags;x;x&=x-1)hit++;
   seen[count][hit]++;
  }
  for(let a=0;a<=n;a++){
   const p=occupied(a,g,w),d=seen[a].reduce((s,x)=>s+x,0);
   if(p.some((x,i)=>Math.abs(x-seen[a][i]/d)>1e-12))throw Error("enumeration mismatch");
   cases++;
  }
 }
 return cases;
}
function analyse(){
 const cases=validate(),rows=[1,6,7,16,32,64,80,90,94,95,96,97,128,256].map(n=>summarize(n));
 const crossover=Array.from({length:1024},(_,i)=>i+1).find(n=>{const r=summarize(n);return r.expectedRetainedBytes<r.loose;});
 return {cases,groups,width,packBytes,looseBytes,crossover,rows};
}
if(typeof module!=="undefined"){module.exports={analyse,occupied,summarize};if(require.main===module)console.log(JSON.stringify(analyse(),null,2));}
