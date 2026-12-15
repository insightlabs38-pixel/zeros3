// LR929: finite delimiter representative equivalence, not an engine benchmark.
const keys=["a","a/","a//","a/a","a/b","a0","a--","a---","a--x","a-x","b","b/","b/x","pre/a","pre/a/","pre/a/x","pre/a-y","pre/b"];
const scopes=["","a","a/","pre/","b","none"], ds=["","/","//","-","--"];
const cmp=(a,b)=>a.key===b.key?(a.id<b.id?-1:a.id>b.id?1:0):a.key<b.key?-1:1;
function group(r,p,d) {if(!d)return null; const i=r.key.indexOf(d,p.length);return i<0?null:r.key.slice(0,i+d.length);}
function filter(rs,p,k,id){return rs.filter(r=>r.key.startsWith(p)&&(r.key>k||(r.key===k&&id!==""&&r.id>id)));}
function walk(rs,p,d,k,max){
 const uploads=[], groups=[];let last=null,g=null,truncated=false;
 for(const r of rs.sort(cmp)){
   const cp=group(r,p,d);
   if(cp!==null&&(cp<=k||cp===g)){last=r;continue;}
   if(uploads.length+groups.length>=max){truncated=true;break;}
   if(cp===null)uploads.push(r.key+"@"+r.id);else{groups.push(cp);g=cp;}
   last=r;
 }
 return JSON.stringify({uploads,groups,truncated,last:truncated?last:null});
}
let checks=0,negatives=0,counter=null,seed=60193;
function random(){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed;}
for(let f=0;f<384;f++){
 const rs=[];
 for(const key of keys)for(const id of ["I0","I1","I2"])if((random()>>>24)%4<2)rs.push({key,id});
 // Deliberately permute the capture order before representative selection.
 for(let i=rs.length-1;i>0;i--){let j=(random()>>>16)%(i+1);[rs[i],rs[j]]=[rs[j],rs[i]];}
 for(const p of scopes)for(const d of ds)for(const k of ["",...keys,"a/z","pre/a0"])for(const id of ["","I0","I1","I9"]){
   const candidates=filter(rs,p,k,k===""?"":id), ord=[], maxima=new Map(), minima=new Map();
   for(const r of candidates){
     const q=group(r,p,d);
     if(q===null){ord.push(r);continue;}
     if(!maxima.has(q)||cmp(r,maxima.get(q))>0)maxima.set(q,r);
     if(!minima.has(q)||cmp(r,minima.get(q))<0)minima.set(q,r);
   }
   for(let cap of [1,2,3,4,7]){
     const a=walk(candidates.slice(),p,d,k,cap),b=walk([...ord,...maxima.values()],p,d,k,cap);
     if(a!==b)throw Error(JSON.stringify({p,d,k,id,cap,a,b}));
     const miss=walk([...ord,...minima.values()],p,d,k,cap);
     if(a!==miss){negatives++;if(counter===null)counter={p,d,k,id,cap,incumbent:JSON.parse(a),earliest:JSON.parse(miss)};}
     checks++;
   }
 }
}
const result={checks,negativeControlDifferences:negatives,counterexample:counter};
if(typeof text==="function")text(result);else console.log(JSON.stringify(result,null,2));

