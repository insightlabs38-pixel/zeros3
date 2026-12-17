"use strict";
const assert=require("node:assert/strict");
function rng(seed){return ()=>((seed=Math.imul(seed,1664525)+1013904223>>>0)>>>12);}
function same(a,b){return a[0]===b[0]&&a[1]===b[1];}
function decode(entries,previous){
 let cursor=0,hold=null; let cmp=0;
 for(const row of entries){
  if(!hold&&cursor<previous.length){cmp++;if(same(row,previous[cursor])){cursor++;continue;}}
  if(!hold)hold=previous.slice(0,cursor);
  hold.push(row);cursor++;
 }
 return {rows:hold??previous.slice(0,cursor),kept:hold?hold.length:0,cmp,alias:hold===null};
}
function union(roots){
 const kinds=[new Map(),new Map()];
 for(const root of roots)for(let j=0;j<2;j++)for(const [id,sz] of root[j]){
  const m=kinds[j];if(!m.has(id))m.set(id,sz);
 }
 return JSON.stringify(kinds.map(m=>[...m].sort((a,b)=>a[0]-b[0])));
}
function world(seed,shape){
 const r=rng(seed);
 return Array.from({length:12},(_,order)=>{
  const kinds=[];
  for(const j of [0,1]){
   const start=96+j*48+(r()%13)-(seed%5), n=shape==="same"?96+j*48:
    shape==="nearPrefix"?96+j*48+(order%3)-1:shape==="trailing"?96+j*48+order:shape==="shorter"?96+j*48-order:start;
   const rows=Array.from({length:n},(_,i)=>{
    const id=shape==="disjoint"?i+1000*order:shape==="mixed"&&order%3===0?i+4000*order:i;
    const size=100+i%29+(shape==="nearPrefix" && i===n-2?order%11:0);
    return [id,size];
   });
   kinds.push(rows);
  }
  return kinds;
 });
}
const table={};
for(const shape of ["same","nearPrefix","trailing","shorter","disjoint","mixed"]){
 const s={n:0,stockRows:0,materializedRows:0,compareRows:0,aliasRuns:0};
 for(let seed=1;seed<=1024;seed++){
  const roots=world(seed,shape);
  const candidate=[];
  let previous=[[],[]];
  for(const root of roots){
   const exec=root.map((rows,j)=>decode(rows,previous[j]));
   previous=exec.map(x=>x.rows);
   candidate.push(previous);
   for(let j=0;j<2;j++){
    assert.equal(JSON.stringify(root[j]),JSON.stringify(previous[j]));
    s.stockRows+=root[j].length;
    s.materializedRows+=exec[j].kept;s.compareRows+=exec[j].cmp;s.aliasRuns+=Number(exec[j].alias);
   }
  }
  assert.equal(union(roots),union(candidate));
  s.n++;
 }
 table[shape]=s;
}
console.log(JSON.stringify(table,null,2));
