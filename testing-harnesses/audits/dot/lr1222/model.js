console.log(JSON.stringify((function(){
// LR1222: exact root-label/pack insertion algebra; not Go timing.
let seed=1222;
const U=n=>{seed=(Math.imul(seed,1103515245)+12345)>>>0;return (seed>>>9)%n;};
function build(f,mode){
 const map=new Map();let formed=0,inserts=0,probes=0;
 for(const root of f){
   let label, last=-1;const seen=mode===3?new Set():null;
   if(mode===0){label=root.id;formed++;}
   for(const p of root.refs){
     probes++;
     if(p<0||p%3===2)continue;
     if(mode===2&&p===last)continue;
     if(seen&&seen.has(p))continue;
     if(seen)seen.add(p);
     last=p;
     if(label===undefined){label=root.id;formed++;}
     let o=map.get(p);
     if(o===undefined){o=new Set();map.set(p,o);}
     if(o.size<=64){o.add(label);inserts++;}
   }
 }
 return {key:JSON.stringify([...map].sort((a,b)=>a[0]-b[0]).map(([p,v])=>[p,[...v].sort()])),formed,inserts,probes,saturated:[...map.values()].filter(v=>v.size>64).length};
}
const sums=[];
for(const mode of ["hot-heavy","cold-runs","mixed","alternating"])
for(const n of [8,32,96]){
  let rows=Array.from({length:4},()=>({formed:0,inserts:0,probes:0,saturated:0}));
  for(let i=0;i<128;i++){
   const f=[];
   for(let j=0;j<72;j++){
    const id=(j%68%4)+"\x00b\x00"+String.fromCharCode(240+(j%68%12))+"key"+(j%68);
    const refs=[];
    let last=0;
    for(let r=0;r<44;r++){
      let p;
      if(mode==="hot-heavy")p=(j%9===0&&U(8)===0)?(U(n)*3):2+U(n)*3;
      else if(mode==="cold-runs")p=r%7===0?U(n):last;
      else if(mode==="alternating")p=(r%2)*3+(j%3)*6;
      else p=U(n+4)-4;
      refs.push(p);last=p;
    }
    f.push({id,refs});
   }
   const first=build(f,0);
   for(let a=0;a<4;a++){
    const out=a?build(f,a):first;
    if(out.key!==first.key)throw Error(`member change ${mode} ${n} ${i} ${a}`);
    for(const k of ["formed","inserts","probes","saturated"])rows[a][k]+=out[k];
   }
  }
  sums.push({geometry:mode,width:n,cases:128,arms:rows});
}
return sums;
})(),null,2));
