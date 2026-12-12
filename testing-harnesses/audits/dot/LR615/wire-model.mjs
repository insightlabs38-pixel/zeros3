// LR615: exact encoding sizes, with an index-wide upper bound. No new format.
const N=131072;
const p4=n=>Math.ceil(n/4096)*4096;
const put=(o,x)=>{while(x>=128){o.push((x&127)|128);x>>>=7}o.push(x)};
const decode=b=>{let i=0;return ()=>{let x=0,s=0;do{if(i>=b.length)throw Error("truncated model");const v=b[i++];x+=(v&127)*2**s;s+=7;if(v<128)return x}while(s<35);throw Error("oversize model")}};
function delta(ids){const o=[];let p=0;for(const id of ids){put(o,id-p);p=id}return o}
function runs(ids){const o=[];let i=0,p=0;while(i<ids.length){const a=ids[i];let j=i+1;while(j<ids.length&&ids[j]===ids[j-1]+1)j++;put(o,a-p);put(o,j-i);p=ids[j-1];i=j}return o}
function check(ids,d,r,bitmap){
 let a=0,i=0;
 const getD=decode(d),getR=decode(r);
 for(const value of ids){a+=getD();if(a!==value)throw Error("delta failed")}
 a=0;
 while(i<ids.length){a+=getR();const n=getR();if(n===0)throw Error("bad run");for(let j=0;j<n;j++){if(ids[i++]!==a)throw Error("run failed");a++}a--;}
 for(let j=1,k=0;j<=N;j++){const hit=!!(bitmap[(j-1)>>>3]&(1<<((j-1)&7)));if(hit!==(ids[k]===j))throw Error("bitset failed");if(hit)k++}
}
let rnd=0x6158;
const x=()=>{rnd^=rnd<<13;rnd^=rnd>>>17;rnd^=rnd<<5;return rnd>>>0};
const out=[];
for(const lane of ["sparse","dense-striped","dense-random","dense-clustered","near-full"]){
 const ids=[];
 const b=new Uint8Array(N/8);
 for(let i=1;i<=N;i++){
  if(lane==="sparse"?i%193===0:lane==="dense-striped"?i%2===0:lane==="dense-random"?(x()&7)<4:lane==="dense-clustered"?i%8192<4096:(x()&31)!==0){
   ids.push(i);b[(i-1)>>>3]|=1<<((i-1)&7);
  }
 }
 const d=delta(ids),r=runs(ids);
 check(ids,d,r,b);
 const raw=ids.length*4;
 // 64 B format envelope assumption, identical for candidate encodings.
 const selected=Math.min(p4(d.length+64),p4(r.length+64),p4(b.length+64));
 const catalog=p4(12+44*N);
 // Catalog plus tombstone lower bound excludes posting runs entirely.
 out.push({lane,ids:ids.length,raw,delta:d.length,run:r.length,bitmap:b.length,
 selected,upperPercent:Math.round(100000*(p4(raw)-selected)/(catalog+p4(raw)))/1000,
 impossibleZeroFileBound:Math.round(100000*p4(raw)/(catalog+p4(raw)))/1000});
}
console.log(JSON.stringify(out,null,2));

