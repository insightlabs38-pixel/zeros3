import fs from 'node:fs';import path from 'node:path';import crypto from 'node:crypto';import {pathToFileURL} from 'node:url';
const root=process.argv[2],out=process.argv[3];fs.mkdirSync(out,{recursive:true});
const sha=b=>crypto.createHash('sha256').update(b).digest('hex');
const {MeshoptDecoder:dec}=await import(pathToFileURL(path.join(root,'meshopt_decoder.mjs')));
const {MeshoptEncoder:enc}=await import('data:text/javascript;base64,'+fs.readFileSync(path.join(root,'meshopt_encoder.js')).toString('base64'));
await Promise.all([dec.ready,enc.ready]);const items=[];let i=0;
function add(name,wire,decoded,count,stride,kind){
 const w='wire-'+i+'.bin',d='decoded-'+i+'.bin';i++;
 fs.writeFileSync(path.join(out,w),wire);fs.writeFileSync(path.join(out,d),decoded);
 items.push({name,kind,wire:w,decoded:d,wireSHA:sha(wire),decodedSHA:sha(decoded),wireBytes:wire.length,decodedBytes:decoded.length,count,stride});
}
for(const name of fs.readdirSync(root).filter(x=>x.endsWith('.gltf')).sort()){
 const [model,variant]=name.split('--');const doc=JSON.parse(fs.readFileSync(path.join(root,name)));
 for(let k=0;k<doc.bufferViews.length;k++){
  const q=doc.bufferViews[k],x=q.extensions?.KHR_meshopt_compression??q.extensions?.EXT_meshopt_compression;if(!x||!['INDICES','TRIANGLES'].includes(x.mode))continue;
  const d=doc.buffers[x.buffer];if(!d.uri||/[\\/:]/.test(d.uri))throw Error('explicit fixture');
  const b=fs.readFileSync(path.join(root,model+'--'+variant+'--'+d.uri));
  const wire=b.subarray(x.byteOffset??0,(x.byteOffset??0)+x.byteLength);
  const decoded=new Uint8Array(x.count*x.byteStride);dec.decodeGltfBuffer(decoded,x.count,x.byteStride,wire,x.mode,'NONE');
  if(x.mode==='INDICES')add(name+'/'+k,wire,decoded,x.count,x.byteStride,'actual original index sequence');
  else if(model!=='MeshoptCubeTest'){
    // Real triangle-derived index sequence encoded by official producer.
    const encoded=enc.encodeIndexSequence(decoded,x.count,x.byteStride),verify=new Uint8Array(decoded.length);dec.decodeIndexSequence(verify,x.count,x.byteStride,encoded);
    if(sha(verify)!==sha(decoded))throw Error('official generated sequence proof');
    add(name+'/'+k,encoded,decoded,x.count,x.byteStride,'official generated sequence of genuine triangle source');
  }
 }
}
console.log(JSON.stringify(items,null,2));
