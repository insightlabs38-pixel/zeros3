// LR419: synthetic shared-cache sensitivity replay. Node >= 18. No dependencies.
const Ki=1024;
const modes=['FIFO','clock','defer','partition'];
function trace(name,seed){
 let x=seed>>>0;
 const u=()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)/4294967296};
 const a=[];
 for(let i=0;i<1200;i++){
  let k;
  if(name==='six-cycle') k=i%6;
  if(name==='eight-uniform') k=Math.floor(8*u());
  if(name==='hot-scan') k=u()<.76 ? Math.floor(3*u()) : 100+i;
  if(name==='phase') k=(i<600?0:6)+(u()<.82?Math.floor(3*u()):3+Math.floor(3*u()));
  if(name==='cross-kind') k=(i%5===0?4+Math.floor(4*u()):Math.floor(3*u()));
  if(name==='burst') k=Math.floor(i/12)%11;
  if(k==null)throw Error(name);
  a.push(k);
 }
 return a;
}
// Four known wide structural shapes plus narrow controls (rough, rounded charges).
// Manifest/root sizes and costs are synthetic; repeat all specified hypotheses.
const sizes=[
 [184,468],[396,790],[184,468],[396,790],[28,36],[32,21],[160,420],[320,760]
];
function replay(seq,mode,max,root,weights){
 let used=0,derived=0,peak=0;
 const misses=[0,0,0],hits=[0,0,0],reject=[0,0,0];
 const slots=new Map(),ghost=new Map();
 function rem(key){
  const e=slots.get(key);slots.delete(key);
  used-=e.bytes;if(e.layer===2)derived-=e.bytes;
 }
 function evict(derivedOnly){
  while(true){
   let found=false;
   for(const [key,e] of slots){
    if(derivedOnly&&e.layer!==2)continue;
    if(mode==='clock'&&e.ref){
     e.ref=false;slots.delete(key);slots.set(key,e);found=true;break;
    }
    rem(key);return;
   }
   if(!found)throw Error('no victim');
  }
 }
 for(let i=0;i<seq.length;i++){
  const k=seq[i],sz=sizes[k%sizes.length],all=[root,sz[0]*Ki,sz[1]*Ki];
  for(let layer=0;layer<3;layer++){
   const bytes=all[layer];if(bytes===0)continue;
   const key=3*k+layer,e=slots.get(key);
   if(e){
    hits[layer]++;if(mode==='clock')e.ref=true;
    continue;
   }
   misses[layer]++;
   if(bytes>max/4){reject[layer]++;continue}
   if(mode==='defer'&&layer===2&&bytes>=max/8){
    const older=ghost.get(key);
    ghost.delete(key);ghost.set(key,i);
    if(ghost.size>128)ghost.delete(ghost.keys().next().value);
    if(older===undefined||i-older>96){reject[layer]++;continue}
   }
   if(mode==='partition'&&layer===2){
    const lim=Math.floor(max*.52);
    while(derived+bytes>lim)evict(true);
   }
   // Clock marks only a hit, not insertion. For each insertion there is
   // a finite number of mark clears because requests are modeled serially.
   slots.set(key,{layer,bytes,ref:false});used+=bytes;if(layer===2)derived+=bytes;
   while(used>max)evict(false);
   peak=Math.max(peak,used);
  }
  const exact=[...slots.values()].reduce((s,e)=>s+e.bytes,0);
  if(exact!==used||peak>max)throw Error('bookkeeping');
 }
 const work=misses.reduce((v,n,i)=>v+n*weights[i],0);
 return {work,hits,misses,reject,peak};
}
function compare(){
 const names=['six-cycle','eight-uniform','hot-scan','phase','cross-kind','burst'];
 const specs=[];
 for(const name of names)for(const cap of [3,4,8])for(const root of [32,128,256])for(const weights of [[1,1,3],[2,4,3],[0.5,1,9]])for(const seed of [971,3149,65521]){
  const seq=trace(name,seed);
  const y=modes.map(m=>replay(seq,m,cap*1024*Ki,root*Ki,weights));
  specs.push({name,cap,root,weights,seed,y});
 }
 const summary=[];
 for(const name of names)for(const cap of [3,4,8]){
  const rows=specs.filter(q=>q.name===name&&q.cap===cap);
  summary.push([name,cap,...modes.slice(1).map((_,i)=>{
   const r=rows.map(q=>q.y[i+1].work/q.y[0].work).sort((a,b)=>a-b);
   return {best:+r[0].toFixed(3),median:+r[r.length>>1].toFixed(3),worst:+r.at(-1).toFixed(3),win:r.filter(x=>x<.995).length,lose:r.filter(x=>x>1.005).length};
  })]);
 }
 return {modes,caseCount:specs.length,summary};
}
console.log(JSON.stringify(compare(),null,2));

for(const [name,cap,root] of [['six-cycle',4,32],['six-cycle',4,128],['hot-scan',4,128],['burst',4,128],['phase',8,128]]){const seq=trace(name,971);console.log(JSON.stringify([name,cap,root,...modes.map(m=>{const q=replay(seq,m,cap*1024*Ki,root*Ki,[1,1,3]);return [m,q.work,q.misses,q.reject]})]))}
