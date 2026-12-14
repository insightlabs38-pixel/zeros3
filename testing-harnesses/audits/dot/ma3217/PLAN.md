# MA3217: One-stamp DF95/96 qualified portfolio

Combine MA3203 (four qualified snapshot/cache-reader changes), MA3209
(point-only Copy/Restore authority inventory and walked-root length)
and MA3211 (two bounded multipart selectors). Regenerate a single
producer stamp and verify forward and inverse against untouched owner.
Run cross-subsystem native and race checks and both Linux builds.
Exclude pin shortcuts, packed caches, roster cache prototypes and any
first-page upload selection. Independent patches remain reusable.
