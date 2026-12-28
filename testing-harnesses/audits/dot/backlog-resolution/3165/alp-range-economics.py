import pathlib,sys,json,struct,statistics,hashlib
exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0])
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert sha(b)=='b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0'
footer=struct.unpack('<I',b[-8:-4])[0];r=Compact(b[-8-footer:-8]);meta=r.val(12)
cases=json.load(open('studies/3164/out/result.json'));rows=[]
for x in cases:
 md=meta[4][x['group']][1][x['column']][3];start=md[9];end=start+md[7];q=Compact(b[start:end]);h=q.val(12);assert h[1]==0 and h[5][2]==10 and md[4]==0 and start+q.i+h[3]==end
 a=start+q.i;levels=4+struct.unpack_from('<I',b,a)[0];vecs=x['vector_bytes'];table=7+4*len(vecs);assert levels+table+sum(vecs)==h[3]
 # Model explicitly uses requested bytes under incumbent 512-byte header window.
 # No physical device/pack or CPU claim; footer amortization only if reused.
 header=min(512,end-start);crc=4 in h
 full=header+h[3];fixed=header+levels+table+(h[3] if crc else 0)
 selected=[fixed+v for v in vecs];first=selected[0];med=statistics.median(selected)
 rows.append(dict(group=x['group'],column=x['column'],vectors=len(vecs),page_bytes=h[3],header_read=header,levels=levels,table=table,crc=crc,full_request=full,first_request=first,median_request=med,all_separate=sum(selected),vector_payload=sum(vecs),shared_open_footer=footer+12))
print(json.dumps(dict(source_sha=sha(b),footer_bytes=footer,groups=len(meta[4]),pages=len(rows),vectors=sum(x['vectors'] for x in rows),full_pages=sum(x['full_request'] for x in rows),one_per_page=sum(x['first_request'] for x in rows),all_independent=sum(x['all_separate'] for x in rows),all_vector_payload=sum(x['vector_payload'] for x in rows),with_footer_one_per_page=sum(x['first_request']+x['shared_open_footer'] for x in rows),with_footer_full_pages=sum(x['full_request']+x['shared_open_footer'] for x in rows),crc_pages=sum(x['crc'] for x in rows),rows=rows),indent=2))
