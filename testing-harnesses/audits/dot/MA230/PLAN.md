# MA230 active: native mixed-layout snapshot lifecycle

MA229 exact base 174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf.
Keep 7 KiB minimum scoped to the lab snapshot builder only. Use actual
Store publication, reopening, snapshot expiry and page sweep. Check
stock, pure 7 KiB, mixed older/newer roots, and scratch repage of every
retained descriptor. Underlying ZMP1 records and reader unchanged.

12 ordinary native fixtures passed exact portable bytes. Git pure
page blocks 884,736 to 667,648; mixed retains 1,331,200. Repage
requires 1,503,232 B before sweep, then 667,648 B. Stable repeated
root history keeps its old cohort until the final old root expires.
Confirm archived baseline executable and focused race before closing.
No default or in-place migration selected for an existing store.
