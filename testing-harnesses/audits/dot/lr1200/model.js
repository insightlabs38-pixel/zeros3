// LR1200: logical-view aggregation only; not an engine timing test.
const keys=["a/a","a/b","b/a"], splits=[null,"a/","a/a","b/","missing/"];
const LIST=[null, [2], [4,7,10], "unavailable"];
const assert=(v)=>{if(!v)throw Error("parity")};
const match=(key,sel)=>sel==null||key.startsWith(sel);
function flat(base,overlay,sel){
  const rows=[];
  for(const k of keys){
    const v=overlay.has(k)?overlay.get(k):base.get(k);
    if(v==="unavailable")return "incomplete "+k;
    for(const z of v??[]) rows.push([k,z]);
  }
  const out=rows.filter(([k])=>match(k,sel));return [out.length,out.reduce((s,[_,n])=>s+n,0)];
}
function fold(base,overlay,sel,skip=false){
  let rows=0,bytes=0;
  for(const k of keys){
    if(skip&&!match(k,sel))continue;
    const v=overlay.has(k)?overlay.get(k):base.get(k);
    if(v==="unavailable")return "incomplete "+k;
    if(v&&match(k,sel)){rows+=v.length;for(const z of v)bytes+=z}
  }
  return [rows,bytes];
}
const eq=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const integers=(base,n)=>{
  const arr=[];for(let k=0;k<keys.length;k++){arr.push(n%base);n=Math.floor(n/base)}return arr;
};
let cases=0,skipOverErrors=0,changedWithReopenLayer=0;
for(let i=0;i<64;i++){
  const vals=integers(4,i);
  const base=new Map(keys.map((k,n)=>[k,LIST[vals[n]]]));
  for(let j=0;j<125;j++){
    const updates=integers(5,j), overlay=new Map;
    for(let n=0;n<keys.length;n++) if(updates[n]>0)overlay.set(keys[n],LIST[updates[n]-1]);
    for(const sel of splits){
      const exact=flat(base,overlay,sel);
      assert(eq(exact,fold(base,overlay,sel)));
      if(!eq(exact,fold(base,overlay,sel,true)))skipOverErrors++;
      if(!eq(exact,flat(base,new Map,sel)))changedWithReopenLayer++;
      cases++;
    }
  }
}
if(cases!==40000||skipOverErrors===0||changedWithReopenLayer===0)throw Error("bad coverage");
console.log(JSON.stringify({cases,exactFoldErrors:0,skipOverErrors,changedWithReopenLayer}));
