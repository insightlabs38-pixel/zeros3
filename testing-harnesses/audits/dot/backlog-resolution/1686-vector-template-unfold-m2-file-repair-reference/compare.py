import json,sys
d=[json.loads(x)for x in open(sys.argv[1])]
print('width\tfamily\tstorage_overhead\tscalar_single_helper\tvector_single_helper\thelper_reduction_pct\trepair_wall_ratio\tencode_wall_ratio\tscalar_double_helper\tvector_double_helper')
for e in d:
 if not e.get('vector'):continue
 b=next(v for v in d if v.get('width')==e['width'] and v.get('family')==e['family'] and v.get('vector') is False)
 print('\t'.join(map(str,[e['width'],e['family'],(e['data_bytes']+e['parity_bytes'])/e['data_bytes'],b['single_helper_bytes'],e['single_helper_bytes'],100*(1-e['single_helper_bytes']/b['single_helper_bytes']),e['single_ns']/b['single_ns'],e['encode_ns']/b['encode_ns'],b['double_helper_bytes'],e['double_helper_bytes']])))
