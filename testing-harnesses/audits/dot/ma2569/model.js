
function inspect(shapes, mode) {
  const capacity = Math.max(...shapes.map(x=>x.limit));
  const initial = {held:0, w:shapes.map(()=>["new",0])};
  const seen = new Set([JSON.stringify(initial)]);
  const queue = [{s:initial, path:[]}];
  let over=null, inaccurate=null, differed=null, terminals=0, edges=0;
  for (let i=0;i<queue.length;i++) {
    const {s,path}=queue[i];
    const owned=s.w.reduce((n,v,j)=>n+(v[0]==="owned"?shapes[j].need:0),0);
    if(s.held>capacity && !over)over=path;
    if(s.held!==owned && !inaccurate)inaccurate=path;
    let progress=false;
    for(let j=0;j<shapes.length;j++) {
      const [phase,recorded]=s.w[j],{need,limit}=shapes[j];
      const n=JSON.parse(JSON.stringify(s));
      let what="";
      if(phase==="new"){
        if(mode==="legacy"){
          n.held+=need;
          if(n.held<=limit){n.w[j]=["owned",0];what="admit";}
          else {n.w[j]=["refund",0];what="add then wait to refund";
            if(owned+need<=limit && !differed)differed=[...path,j+" "+what];
          }
        }else{
          if(s.held>limit||need>limit-s.held){n.w[j]=["rejected",0];what="reject";}
          else {n.w[j]=["cas",s.held];what="snapshot";}
        }
      }else if(phase==="cas"){
        if(s.held!==recorded){n.w[j]=["new",0];what="retry";}
        else{n.held+=need;n.w[j]=["owned",0];what="admit";}
      }else if(phase==="refund"){n.held-=need;n.w[j]=["rejected",0];what="refund";}
      else if(phase==="owned"){n.held-=need;n.w[j]=["done",0];what="release";}
      else continue;
      if(n.held<0)throw Error("negative accounting");
      progress=true;edges++;
      const id=JSON.stringify(n);
      if(!seen.has(id)){seen.add(id);queue.push({s:n,path:[...path,j+" "+what]});}
    }
    if(!progress){terminals++;if(s.held!==0||owned!==0)throw Error("unreleased accounting");}
  }
  return {states:seen.size,edges,terminals,over,inaccurate,differed};
}
const shapes = [
  [{need:1,limit:1},{need:1,limit:1},{need:1,limit:1}],
  [{need:2,limit:3},{need:1,limit:3},{need:2,limit:2},{need:1,limit:1}],
  [{need:2,limit:1},{need:2,limit:2},{need:3,limit:3}],
];
const results=shapes.map(s=>({s,legacy:inspect(s,"legacy"),guard:inspect(s,"guard")}));
for(const v of results)if(!v.legacy.over||!v.legacy.inaccurate||v.guard.over||v.guard.inaccurate||v.guard.differed)throw Error("unexpected fixture outcome");
const max=(1n<<63n)-1n;
if((max-1n)+2n<=max || 2n<=max-(max-1n))throw Error("overflow guard should reject");

console.log(JSON.stringify(results,null,2));
