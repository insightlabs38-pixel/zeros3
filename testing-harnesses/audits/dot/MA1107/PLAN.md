# MA1107: same 2 MiB cache, original compact vs projected read plan (staged)

At the fixed existing shared cap, compare no memo, original 96-byte compact segments, and the LR414 projection that replaces full page structs and raw pointer views. Validate the full typed recipe first and rehydrate only segments touched by serving. Track fallback, actual ineligible roots, accounting and exact signed ranges for one, two, and four mixed roots, then Verify independently and rerun under race. This is a lab measurement, not a new cache limit or default.
