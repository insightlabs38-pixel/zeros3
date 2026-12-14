const rand0=(seed)=>()=>{seed ^= seed<<13;seed ^= seed>>>17;seed ^= seed<<5;return seed>>>0;};
function exercise(shape,salt,window,gap) {
 const r=rand0(salt);const q=[]; const packs=48;const per=384;
 const saltKey=(p,o)=>((p*104729) ^ (o*65537)^salt)>>>0;
 for(let p=0;p<packs;p++)for(let o=0;o<per;o++){
  let pp=p, oo=o;
  if(shape==="wide-fanout"){pp=(p+11*(o%23))%packs;oo=(113*o+p)%per;}
  if(shape==="fragmented"){pp=(p+11*(o%7))%packs;oo=(113*o+p)%per;}
  if(shape==="striped"){pp=(p+o%4)%packs;oo=o;}
  if(shape==="sparse"){if(o%11)continue; pp=(p+o%4)%packs;oo=(113*o+p)%per;}
  if(shape==="native-local"&&o%7===0)continue;
  q.push({id:q.length,p:pp,o:oo*8192,n:(pp+oo)%5===0?8192:4096,k:saltKey(pp,oo)});
 }
 let asked=0, returned=0, calls=0, peak=0, switches=0,last=-1,opens=0,repl=0; const fds=[];const out=new Uint32Array(q.length);
 for(let i=0;i<q.length;i+=window){
  const v=q.slice(i,i+window);
  if(window>1)v.sort((a,b)=>a.p-b.p||a.o-b.o||a.id-b.id);
  let z=null;
  peak=Math.max(peak,v.reduce((s,x)=>s+x.n,0));
  for(const x of v){
   asked+=x.n;
   if(!z||x.p!==z.p||x.o>z.end+gap||x.o<z.start){
     if(z)returned+=z.end-z.start;
     if(last!==x.p){switches++;last=x.p;}
     if(!fds.includes(x.p)){opens++; if(fds.length<8)fds.push(x.p);else{fds[repl]=x.p;repl=(repl+1)%8;}}
     calls++; z={p:x.p,start:x.o,end:x.o+x.n};
   }else{
     z.end=Math.max(z.end,x.o+x.n);
   }
   const value=saltKey(x.p,x.o/8192);
   if(value!==x.k) throw Error("wrong payload: "+x.id);
   out[x.id]=value;
  }
  if(z)returned+=z.end-z.start;
 }
 for(const x of q)if(out[x.id]!==x.k)throw Error("changed output ordinal "+x.id);
 return [q.length,calls,switches,asked,returned,peak,opens];
}
const results=[];
for(const shape of ["native-local","striped","fragmented","wide-fanout","sparse"]){
 for(const salt of [5017,9643])for(const [win,gap] of [[1,0],[32,0],[128,0],[128,4096],[512,4096]]){
  results.push([shape,salt,win,gap,...exercise(shape,salt,win,gap)]);
 }
}
console.log(JSON.stringify(results));
