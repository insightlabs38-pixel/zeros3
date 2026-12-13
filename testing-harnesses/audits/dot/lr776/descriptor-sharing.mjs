import {readFileSync} from 'node:fs';
const root=process.argv[2]??'lr735/tmp';
const files={cmake43_5:'cmake-4.3.5-gzip.refs',cmake43_6:'cmake-4.3.6-gzip.refs',curl823:'curl-8.23.0-gzip.refs',curl824:'curl-8.24.0-gzip.refs'};
const refs=Object.fromEntries(Object.entries(files).map(([k,v])=>[k,readFileSync(root+'/'+v).toString('base64')]));
const results=(function(fixtures){
const alpha='ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
function parse(str) {
 const arr=[];let b=0,bits=0;
 for(const c of str){const x=alpha.indexOf(c);if(x<0)continue;b=(b<<6)|x;bits+=6;if(bits>=8){bits-=8;arr.push((b>>>bits)&255);}}
 if(arr.length%36!==0||arr.length===0)throw Error('untrusted fixture shape');
 const rows=[];
 for(let i=0;i<arr.length;i+=36){
  const h=arr.slice(i,i+32).map(v=>v.toString(16).padStart(2,'0')).join('');
  let n=0;for(let j=3;j>=0;j--)n=(n<<8)|arr[i+32+j];
  if(n<1||n>1048576)throw Error('outside fixture length');
  rows.push({sha256:h,length:n});
 }
 return rows;
}
const d=Object.fromEntries(Object.entries(fixtures).map(([name,b])=>[name,parse(b)]));
const reps=(a,n)=>Array.from({length:n},()=>a);
const waves={
 distinct_releases:Object.values(d),
 cmake_aliases:reps(d.cmake43_6,12),
 separate_source_versions:[...reps(d.cmake43_5,2),...reps(d.cmake43_6,2),...reps(d.curl823,2),...reps(d.curl824,2)],
 mixed_aliases:[...reps(d.curl824,8),...Object.values(d)],
 partial_overlap_only:Array.from({length:4},(_,i)=>d.cmake43_6.slice(i*8,420+i*8)),
 unique_tiny:Array.from({length:200},(_,i)=>[{sha256:(10000+i).toString(16).padStart(64,'0'),length:4096}])
};
const enc=j=>JSON.stringify(j);
const wrap=(items,tail={})=>({version:3,items:items.map(body=>({status:200,body})),...tail});
function analyze(name,lists){
 const items=lists.map((chunks,i)=>({protocol:1, cdc:'gear-v1',hash:'sha256',bucket:'source',key:'archive/item-'+i,version_id:'01234567-0123-4123-a123-0123456789ab',size:chunks.reduce((a,b)=>a+b.length,0),metadata:{cohort:name},chunks}));
 const full=enc(wrap(items));
 const rosters=[],f=new Map(),ridx=new Map();
 lists.forEach(l=>{const k=enc(l);f.set(k,(f.get(k)??0)+1)});
 const rosterItems=items.map(x=>{
  const k=enc(x.chunks);
  if(f.get(k)<2)return x;
  if(!ridx.has(k)){ridx.set(k,rosters.length);rosters.push(x.chunks)}
  return { ...x,chunks:undefined,chunks_ref:ridx.get(k)};
 });
 const roster=enc(wrap(rosterItems,rosters.length?{rosters}:{}));
 const reconstructed=rosterItems.map(x=>{
  if(x.chunks_ref===undefined)return x;
  const {chunks_ref,...y}=x;return {...y,chunks:rosters[chunks_ref]};
 });
 if(enc(wrap(reconstructed))!==full)throw Error('roster reconstruction drift: '+name);
 const unique=new Map(),table=[];
 const chunkItems=items.map(x=>{
  const refs=x.chunks.map(c=>{
   const k=c.sha256+':'+c.length;
   if(!unique.has(k)){unique.set(k,table.length);table.push(c)}
   return unique.get(k);
  });
  return {...x,chunks:refs};
 });
 const chunkWire=enc(wrap(chunkItems,{chunk_dictionary:table}));
 if(enc(wrap(chunkItems.map(x=>({...x,chunks:x.chunks.map(i=>table[i])}))))!==full)throw Error('chunk reconstruction drift: '+name);
 return {name,objects:lists.length,refs:lists.reduce((a,b)=>a+b.length,0),uniqueChunks:table.length,nSharedRosters:rosters.length,stock:full.length,roster:roster.length,chunkDictionary:chunkWire.length};
}
const rows=Object.entries(waves).map(([k,v])=>analyze(k,v));
return rows;
})(refs);
for(const row of results)console.log(JSON.stringify(row));
