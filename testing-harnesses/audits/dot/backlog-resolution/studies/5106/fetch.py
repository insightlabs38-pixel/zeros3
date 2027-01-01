import urllib.request,pathlib,hashlib,json
root=pathlib.Path('/tmp/zs-nested5106');root.mkdir(exist_ok=True)
sha='dd09f3582a7aa86ad6cc6d8445972c845b7b9698'
for name in ('nested_lists.snappy.parquet','nested_maps.snappy.parquet','nested_structs.rust.parquet','null_list.parquet','old_list_structure.parquet','repeated_no_annotation.parquet','repeated_primitive_no_list.parquet','list_columns.parquet','large_string_map.brotli.parquet','map_no_value.parquet'):
 url=f'https://raw.githubusercontent.com/apache/parquet-testing/{sha}/data/{name}'
 b=urllib.request.urlopen(url,timeout=20).read();assert b[:4]==b[-4:]==b'PAR1';(root/name).write_bytes(b);print(json.dumps(dict(name=name,url=url,size=len(b),sha256=hashlib.sha256(b).hexdigest())))
