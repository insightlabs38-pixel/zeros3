import fs from 'node:fs';import path from 'node:path';import crypto from 'node:crypto';import {pathToFileURL} from 'node:url';
const root=process.argv[2],attr=process.argv[3],manifest=process.argv[4],out=process.argv[5];fs.mkdirSync(out,{recursive:true});const sha=b=>crypto.createHash('sha256').update(b).digest('hex');
const {MeshoptDecoder:wasm}=await import(pathToFileURL(path.join(root,'meshopt_decoder.mjs')));const {MeshoptDecoder:ref}=await import('data:text/javascript;base64,'+fs.readFileSync(path.join(root,'meshopt_decoder_reference.js')).toString('base64'));await Promise.all([wasm.ready,ref.ready]);
const rows=[];let i=0;
for(const q of JSON.parse(fs.readFileSync(manifest))){
 if(q.filter==='NONE')continue;
 const wire=fs.readFileSync(path.join(attr,q.wire)),raw=fs.readFileSync(path.join(attr,q.decoded));
 if(sha(wire)!==q.wireSHA||sha(raw)!==q.decodedSHA)throw Error('actual fixture proof');
 const a=new Uint8Array(q.decodedBytes),b=new Uint8Array(q.decodedBytes);wasm.decodeGltfBuffer(a,q.count,q.stride,wire,'ATTRIBUTES',q.filter);ref.decodeGltfBuffer(b,q.count,q.stride,wire,'ATTRIBUTES',q.filter);
 const p='prefilter-'+i+'.bin',w='wasm-'+i+'.bin',r='reference-'+i+'.bin';i++;
 fs.writeFileSync(path.join(out,p),raw);fs.writeFileSync(path.join(out,w),a);fs.writeFileSync(path.join(out,r),b);
 rows.push({name:q.name,filter:q.filter,stride:q.stride,count:q.count,prefilter:p,wasm:w,reference:r,prefilterSHA:sha(raw),wasmSHA:sha(a),referenceSHA:sha(b)});
}
console.log(JSON.stringify(rows,null,2));
