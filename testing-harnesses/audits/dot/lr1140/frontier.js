// Host-independent exact pack/file geometry with measured constant-size inputs.
const total=1024,block=4096,record=379,fixed=80;
const logical=n=>fixed+record*n;
const disk=n=>Math.ceil(logical(n)/block)*block;
function empty(n,k){
 if(k>total-n)return 0;
 let p=1;
 for(let i=0;i<k;i++)p*=(total-n-i)/(total-i);
 return p;
}
function calculate(size){
 const counts=Array.from({length:Math.ceil(total/size)},(_,i)=>Math.min(size,total-i*size));
 const initial=counts.reduce((bytes,n)=>bytes+disk(n),0);
 const survivors=[16,64,256].map(k=>counts.reduce((bytes,n)=>bytes+disk(n)*(1-empty(n,k)),0));
 return {size,files:counts.length,initial,survivors,minOneBlock:counts.every(n=>disk(n)===block)};
}
function analyse(){
 if(logical(16)!==6144||4*logical(64)!==97344||disk(64)!==24576||disk(1024)!==389120)
  throw Error("native controls disagree");
 const all=Array.from({length:1024},(_,i)=>calculate(i+1));
 const dominates=(a,b)=>{
  const x=[a.files,a.initial,...a.survivors],y=[b.files,b.initial,...b.survivors], eps=1e-7;
  return x.every((v,i)=>v<=y[i]+eps)&&x.some((v,i)=>v<y[i]-eps);
 };
 const top=all.filter(a=>!all.some(b=>dominates(b,a)));
 const sizes=[1,4,8,10,11,16,21,32,64,128,1024];
 return {total,block,record,fixed,topCount:top.length,controls:sizes.map(i=>all[i-1]),
  cheapest16For430KiB:all.filter(a=>a.initial<=430*1024).sort((a,b)=>a.survivors[0]-b.survivors[0]||a.files-b.files)[0],
  cheapest16Under410KiB:all.filter(a=>a.initial<=410*1024).sort((a,b)=>a.survivors[0]-b.survivors[0]||a.files-b.files)[0]};
}
if(typeof module!=="undefined"){module.exports={analyse,calculate};if(require.main===module)console.log(JSON.stringify(analyse(),null,2));}
