// Complete abstract cleanup choices; no files are created or removed.
const checkpoint="RESTORE-PROGRESS.json";
const forest=[
 ["a",[["deep",[["near",[]],["older",[]]]],["f",[]],["f.alt",[]]]],
 ["a-",[]],["a.a",[["b",[]],["orphan",[["keep-child",[]]]]]],
 ["b",[["d",[]]]],[checkpoint,[]],["x\\old",[["raw",[]]]]
];
function order(a,b){
 const x=a.split("/"),y=b.split("/");
 for(let i=0;i<Math.min(x.length,y.length);i++)if(x[i]!==y[i])return x[i]<y[i]?-1:1;
 return Math.sign(x.length-y.length);
}
function choices(keep,all=false){
 const out=[];
 const rec=(nodes,parent)=>{
  for(const [name,kids] of [...nodes].sort(([a],[b])=>a<b?-1:a>b?1:0)){
   const path=parent?parent+"/"+name:name;
   if(all){out.push(path);rec(kids,path);}
   else if(keep(path))rec(kids,path);
   else out.push(path);
  }
 };
 rec(forest,"");return out;
}
function run(){
 const pool=choices(null,true).filter(path=>!path.includes("\\")&&path!==checkpoint);
 // Exhaust all presence/absence combinations for inventory-worthy real paths.
 for(let bits=0;bits<1<<pool.length;bits++){
  const rows=pool.filter((_,i)=>bits>>i&1).concat("missing/desired","a/deep/missing").sort(order);
  const map=new Set(rows);map.add(checkpoint);
  let t=0;
  const linear=p=>{
   if(p===checkpoint)return true;
   while(t<rows.length&&order(rows[t],p)<0)t++;
   return t<rows.length&&rows[t]===p;
  };
  if(JSON.stringify(choices(p=>map.has(p)))!==JSON.stringify(choices(linear)))throw Error("skip mismatch at "+bits);
 }
 return {patterns:1<<pool.length,inventoryCases:pool.length,measure:"abstract sorted walk only"};
}
if(typeof module!=="undefined"){module.exports={run};if(require.main===module)console.log(JSON.stringify(run()));}
