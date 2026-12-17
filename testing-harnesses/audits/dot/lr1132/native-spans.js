// Normalize the MA4606 recorded intervals; do not infer them from aggregate bytes.
function spans(log) {
 const out={};
 for (const m of log.matchAll(/MA4606 shape=(cohort|scatter) proof_spans=(\[[^\n]+\])/g)){
  if (out[m[1]]) throw Error("duplicate shape "+m[1]);
  const pairs=[...m[2].matchAll(/\[(\d+) (\d+)\]/g)].map(x=>[+x[1],+x[2]]);
  if(pairs.length!==12 || pairs.some(([lo,hi],i)=>hi<=lo||hi>1048576||i&&lo<pairs[i-1][1])){
   throw Error("invalid native intervals for "+m[1]);
  }
  out[m[1]]=pairs;
 }
 if(!out.cohort||!out.scatter)throw Error("missing proof shape");
 return out;
}
if(require.main===module){
 const fs=require("fs"),args=process.argv.slice(2);
 if(args.length!==2)throw Error("pass verified focus and race logs");
 const result=args.map(x=>spans(fs.readFileSync(x,"utf8")));
 if(JSON.stringify(result[0])!==JSON.stringify(result[1]))throw Error("different native shapes under race");
 console.log(JSON.stringify(result[0],null,2));
}
module.exports={spans};
