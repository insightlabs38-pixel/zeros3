import pathlib,json
from deltalake import DeltaTable
D=pathlib.Path(__file__).resolve().parent
root=D.parent/'2073'/'table';want=DeltaTable(str(root),version=4).to_pyarrow_table().sort_by('row_id')
for i in range(4):
 p=D/'restored'/f'base-{i}';tab=DeltaTable(str(p),version=4)
 got=tab.to_pyarrow_table().sort_by('row_id');assert got.equals(want,check_metadata=True)
 print('actual native imported tree Delta base',i,'target rows',got.num_rows,'live files',len(tab.file_uris()))
