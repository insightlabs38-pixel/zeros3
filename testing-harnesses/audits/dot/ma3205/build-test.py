from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text().replace('MA3204','MA3205')
s=s.replace('MA3205_ROOT','MA3204_ROOT').replace('ma3204Point.Store(arm==1)','ma3204Point.Store(true)\n     ma3205Sized.Store(arm==1)').replace('ma3204InventoryRows.Store(0)','ma3204InventoryRows.Store(0);ma3205Loads.Store(0)')
s=s.replace('defer ma3204Point.Store(false)','defer ma3204Point.Store(false);defer ma3205Sized.Store(false)')
s=s.replace('[]int{0,64,512}','[]int{0,64}')
s=s.replace('if arm==1&&rows!=0||arm==0&&rows<int64((count+1)*18){t.Fatal("inventory not exercised",rows,count,arm)}','loads:=ma3205Loads.Load(); if rows!=0||loads!=int64((3-arm)*18){t.Fatal("unexpected point proof operations",rows,loads,count,arm)}')
s=s.replace('inventory_rows=%d alloc=','inventory_rows=%d root_loads=%d alloc=').replace('count,round,arm,rows,z.TotalAlloc','count,round,arm,rows,loads,z.TotalAlloc')
s=s.replace('signed copy bodies=24','signed copy bodies=16')
s=s.replace('ma3204Point.Store(true)\n defer','ma3204Point.Store(true);ma3205Sized.Store(true)\n defer')
b.write_text(s)
