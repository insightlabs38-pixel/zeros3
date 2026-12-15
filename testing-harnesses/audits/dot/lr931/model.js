// LR931: finite logical witness; no server timing claims.
const rosterOptions=[null,{etag:"aa",size:5},{etag:"bb",size:5},{etag:"aa",size:1}];
const logicalTag=["aa","AA",'"bb"',"",'"AA"'];
const clean=s=>s.replace(/^"+|"+$/g,"").toLowerCase();
function validate(rs,requested,earlySize){
 for(let i=0;i<requested.length;i++){
  const e=rs[i];
  if(e===null)return "missing:"+i;
  if(clean(requested[i])===""||clean(requested[i])!==e.etag)return "etag:"+i;
  if(earlySize&&i+1<rs.length&&e.size<5)return "size:"+i;
 }
 if(!earlySize)for(let i=0;i+1<rs.length;i++)if(rs[i].size<5)return "size:"+i;
 return "ok";
}
let runs=0,earlyMismatch=0,rereadMismatch=0,example=null;
for(let a=0;a<256;a++)for(let x=0;x<625;x++){
 const roster=Array.from({length:4},(_,i)=>rosterOptions[(a>>(i*2))&3]);
 let q=x;const req=[];for(let i=0;i<4;i++){req.push(logicalTag[q%5]);q=Math.floor(q/5);}
 const snapshot=roster.slice(),old=validate(roster,req,false);
 if(old!==validate(snapshot,req,false))throw Error("detached snapshots changed validation");
 const early=validate(snapshot,req,true);
 if(early!==old){earlyMismatch++;if(example===null)example={snapshot,req,old,early};}
 for(let i=0;i<4;i++){
  const mutated=roster.slice();mutated[i]=rosterOptions[((a>>(i*2))+1)&3];
  if(old!==validate(snapshot,req,false))throw Error("mutation changed frozen snapshot");
  if(old!==validate(mutated,req,false))rereadMismatch++;
  runs++;
 }
}
const result={cases:256*625,interleavedReplacementChecks:runs,earlySizeNegativeControlMismatches:earlyMismatch,liveRereadCounterexamples:rereadMismatch,witness:example};
if(typeof text==="function")text(result);else console.log(JSON.stringify(result,null,2));
