import pathlib,shutil,sys
root=pathlib.Path(sys.argv[1]);group=root/'zs-tiledb-group2959';source=root/'zs-tiledb-history2918'
assert (group/'__tiledb_group.tdb').is_file() and (group/'__group').is_dir()
for kind in ('dense','sparse'):
 dest=group/kind
 if not dest.exists():shutil.copytree(source/kind,dest)
for p in (group/'__meta',group/'nested'/'__meta'):p.mkdir(parents=True,exist_ok=True)
