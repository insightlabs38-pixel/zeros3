import {pathToFileURL} from 'node:url';import path from 'node:path';const {MeshoptDecoder:d}=await import(pathToFileURL(path.join(process.argv[2],'meshopt_decoder.mjs')));await d.ready;
const wire=Uint8Array.from([0xa0,1,0xc0,0,0,0,1,0,0,0,...new Array(32).fill(0)]),out=new Uint8Array(4);d.decodeVertexBuffer(out,1,4,wire,'NONE');console.log(Buffer.from(out).toString('hex'));
