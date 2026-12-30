import fs from 'node:fs';import path from 'node:path';import crypto from 'node:crypto';import {pathToFileURL} from 'node:url';
const root=process.argv[2],out=process.argv[3];fs.mkdirSync(out,{recursive:true});const sha=b=>crypto.createHash('sha256').update(b).digest('hex');
const {MeshoptDecoder:d}=await import(pathToFileURL(path.join(root,'meshopt_decoder.mjs')));await d.ready;const rows=[];let i=0;
for(const name of fs.readdirSync(root).filter(x=>x.endsWith('.gltf')).sort()){
 const [model,variant]=name.split('--');const doc=JSON.parse(fs.readFileSync(path.join(root,name)));
 for(let k=0;k<doc.bufferViews.length;k++){
  const q=doc.bufferViews[k],x=q.extensions?.KHR_meshopt_compression??q.extensions?.EXT_meshopt_compression;if(!x||x.mode!=='ATTRIBUTES')continue;
  const b=doc.buffers[x.buffer];if(!b.uri||/[\\/:]/.test(b.uri))throw Error('source URI');
  const src=fs.readFileSync(path.join(root,model+'--'+variant+'--'+b.uri)),wire=src.subarray(x.byteOffset??0,(x.byteOffset??0)+x.byteLength);
  const decoded=new Uint8Array(x.count*x.byteStride);d.decodeGltfBuffer(decoded,x.count,x.byteStride,wire,'ATTRIBUTES','NONE');
  const w='wire-'+i+'.bin',p='decoded-'+i+'.bin';i++;fs.writeFileSync(path.join(out,w),wire);fs.writeFileSync(path.join(out,p),decoded);
  rows.push({name:name+'/'+k,kind:'actual original attribute view prefilter',wire:w,decoded:p,wireSHA:sha(wire),decodedSHA:sha(decoded),wireBytes:wire.length,decodedBytes:decoded.length,count:x.count,stride:x.byteStride,filter:x.filter??'NONE',version:wire[0]&15});
 }
}
console.log(JSON.stringify(rows,null,2));
