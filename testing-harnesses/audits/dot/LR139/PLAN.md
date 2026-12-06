# LR139: Can unchanged V4 pages become usable shared disk extents?
Use both native fixture sizes and six edit profiles, with exact checkpoint
generation proof at each transition. Distinguish page-byte equality,
same-residue coalesced aligned runs, real reflink capability, and exact
copy_file_range reconstruction around changed spans. Record allocated
bytes, readbacks and timing separately. No live checkpoint changes.
