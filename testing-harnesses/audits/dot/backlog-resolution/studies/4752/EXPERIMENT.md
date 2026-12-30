# Original legacy and newer visibility controls

DuckDB 2.0.1, exact v1.5/v2.0 storage checkpoint files with table and unique ART index, 18,000 original rows, full-vector/near-full/sparse/dense deletes and partial last vector. Both produce 12,339 visible rows, but ordinary v2 checkpoint vacuum compacts deleted rows whereas legacy retains 5,661 delete-mask rows. Source and compressed hashes and independent SQL row identity receipts preserved. No implication that physical row IDs are stable across vacuum.
