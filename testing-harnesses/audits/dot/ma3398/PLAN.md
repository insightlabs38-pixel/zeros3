# MA3398: qualify owning small verified components on DF104/105

MA3384's paired stage price avoided 5.24 MB of allocation for 20
verified 256 KiB components across flushes. The loose control
did not show an equivalent gain. The production shape accepts
ownership only from the import closure's fresh, verified buffer,
leaving ordinary segment callers, loose fallback, full digest
verification, publication order, and fault results intact.
Use native signed import, restart/cut controls, and generic caller
copy semantics. Measure no additional whole-import latency here.
