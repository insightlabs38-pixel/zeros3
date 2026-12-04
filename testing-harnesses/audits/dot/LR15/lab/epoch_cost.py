from pathlib import Path
import csv,sys
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow('family geometry before_pages after_pages shared_fraction_pct native_paid_B packed_raw_4k_B packed_raw_paid_saving_pct packed_gzip_4k_B packed_gzip_paid_saving_pct packed_gzip_logical_delta_pct'.split())
for r in csv.DictReader(Path(sys.argv[1]).open(),delimiter='\t'):
 a,b,reuse,union,n,phys,pack,pack_phys=map(int,(r['page_count_a'],r['page_count_b'],r['shared_pages'],r['union_pages'],r['logical_native'],r['physical_native'],r['logical_packed'],r['physical_packed']))
 raw=n+41+44*union
 raw_phys=(raw+4095)//4096*4096
 out.writerow([r['family'],r['scenario'],a,b,round(100*reuse/b,2),phys,raw_phys,round(100*(1-raw_phys/phys),2),pack_phys,round(100*(1-pack_phys/phys),2),round(100*(pack/n-1),2)])
