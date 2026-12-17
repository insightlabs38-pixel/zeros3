// Model only: one staged filesystem roster, one authenticated inventory.
// The existing cleanup removes unlisted directories together with descendants.
const cmp=(a,b)=>{
 const x=a.split("/"),y=b.split("/");
 for(let i=0;i<Math.min(x.length,y.length);i++)
  if(x[i]!==y[i])return x[i]<y[i]?-1:1;
 return x.length-y.length;
};
let seed=943571;
const next=()=>{seed=(1664525*seed+1013904223)>>>0;return seed};
const base=["a","a/0","a/a","a/a/b","a/b","a.","a./a","a-b","a-b/a","a0","a0/y","b","b/a","b/a/b","b/b","c","c/a","c/z","z","z/fi"];
const names=base.slice().sort(cmp);
const parents=(x)=>x.includes("/")?x.slice(0,x.lastIndexOf("/")):null;
const dirs=new Set(names.map(parents).filter(Boolean));
let checked=0,removed=0;
for(let k=0;k<12000;k++){
 const inv=new Set(),disk=new Set();
 for(const x of names){
  const p=parents(x);
  if((next()>>>27)>7&&(!p||inv.has(p)))inv.add(x);
  if((next()>>>25)>30&&(!p||disk.has(p)))disk.add(x);
 }
 const source=[...disk].sort(cmp),keys=[...inv].sort(cmp);
 const isChild=(x,p)=>p!==""&&x.startsWith(p+"/");
 const walk=(contains)=>{
  const keep=[];let skip="";
  for(const x of source){
   if(isChild(x,skip))continue;
   if(contains(x)){keep.push(x);continue;}
   if(dirs.has(x))skip=x;
  }
  return keep;
 };
 let i=0;
 const a=walk(x=>inv.has(x));
 const b=walk(x=>{
  while(i<keys.length&&cmp(keys[i],x)<0)i++;
  return i<keys.length&&cmp(keys[i],x)===0;
 });
 if(JSON.stringify(a)!==JSON.stringify(b))throw Error("different cleanup");
 removed+=source.length-b.length;checked++;
}
console.log(JSON.stringify({checked,removed,dottedSiblingOrder:names.slice(0,11)},null,2));
