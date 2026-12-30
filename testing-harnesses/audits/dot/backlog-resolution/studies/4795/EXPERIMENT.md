# Native physical PostgreSQL heap tuple receipt

Exact4794-only independent successor: original allocated line pointer states and checked tuple extents/header/null bits, retain exact source-bound raw tuple and payload SHA, verify nonoverlap and bounds. Actual 22,969 physical normal tuples,2,084 physical HOT redirects,704 dead and890 unused slots from real A/B/C original relation files,2,231 selected raw payload comparisons against independent pageinspect MD5. Extracted native passes. Full owner conditional. No SQL-visible inference from physical XID/CTID alone.
