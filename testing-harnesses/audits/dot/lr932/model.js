// LR932: host-side structural size model; Go exactness is tested separately.
const groups=[0,1,128,8192,65536], out=[];
function record(i){
 const v={version_id:String(i).padStart(38,"0"),size:i*1024,etag:String(i).padStart(32,"0"),content_type:i%256===0?"text/例&test":"application/std",timestamp:"2026-12-15T01:02:03.141121Z",status:i===0?"current":"historical"};
 if(i>0&&i%11===0)v.deleted=true;
 return v;
}
for(const n of groups){
 const rows=Array.from({length:n},(_,i)=>record(i));
 const event=rows.length===0?null:rows;
 const old=JSON.stringify(event,null,2)+"\n";
 const fragments=rows.map(row=>JSON.stringify(row,null,2).split("\n").map(s=>"  "+s).join("\n"));
 const individual=rows.length===0?"null\n":"[\n"+fragments.join(",\n")+"\n]\n";
 const count=s=>Array.from(s).reduce((n,c)=>{const x=c.codePointAt(0);return n+(x<128?1:x<2048?2:x<65536?3:4);},0);
 if(old!==individual)throw Error("record framing or indentation changed");
 out.push({records:n,compactArrayBytes:count(JSON.stringify(event)),prettyOutputBytes:count(old),largestPrettyRowBytes:Math.max(0,...fragments.map(count)),explicitWriterCapBytes:64*1024});
}
if(typeof text==="function")text(out);else console.log(JSON.stringify(out,null,2));
