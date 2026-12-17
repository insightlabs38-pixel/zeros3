'use strict';
const max=16<<20,digest="0123456789abcdef".repeat(4);
function utf8(s){let n=0;for(const ch of s){const p=ch.codePointAt(0);n+=p<128?1:p<2048?2:p<65536?3:4}return n}
function code(x){return JSON.stringify(x).replace(/[<>&\u2028\u2029]/g,p=>"\\u"+p.charCodeAt(0).toString(16).padStart(4,"0"))}
function request(key,chunks){
 return {protocol:1,cdc:"pinned-v1",hash:"sha256",bucket:"demo",key,content_type:"application/octet-stream",
  metadata:{"escape":"<&é\u2028\t","shape":"<sample\ny>"},chunks,expect_absent:false,expected_etag:"\"previous\"",if_unchanged:true};
}
function counted(items){
 if(items===null)return 26;
 let n=utf8(code({version:3,items:[]}))+Math.max(0,items.length-1);
 for(const item of items){
  n+=utf8(code({...item,chunks:null}));
  if(item.chunks===null)continue;
  n+=2-4+Math.max(0,item.chunks.length-1);
  for(const v of item.chunks)n+=utf8('{"sha256":"')+64+utf8('","length":')+String(v.length).length+1;
 }
 return n;
}
function compare(items){
 const truth=utf8(code({version:3,items}));const computed=counted(items);
 if(truth!==computed) throw Error(JSON.stringify({truth,computed}));
 return truth;
}
for(const test of [null,[],[request("é/空<&",null)],[request("empty",[])],[request("one",[{"sha256":digest,length:16384}])]])compare(test);
for(let i=0;i<500;i++){
 let entries=Array.from({length:i%7},(_,k)=>request("é/💡 <& \n"+k,
 k%5===0?null:Array.from({length:(i+k)%11},(_,j)=>({sha256:digest,length:[1,9,10,999,16384,65535,99999,100000,262144][(i+j)%9]}))));
 compare(entries);
}
const head=request("big/✨",null), once={sha256:digest,length:65537};
const empty=counted([head]),width=counted([{...head,chunks:[once]}])-empty+3;
const refs=Math.floor((max-empty+3)/width);
for(const count of [refs-1,refs,refs+1]){
 let item={...head,chunks:new Array(count).fill(once)}, n=compare([item]);
 console.log(JSON.stringify({refs:count,encoded:n,admitted:n<=max}));
}
