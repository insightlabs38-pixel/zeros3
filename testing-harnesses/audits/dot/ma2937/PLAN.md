# MA2937 · Remove unused whole-store listing from single-object availability

CopyObject and history restore call authAvailable to prove an
individual source closure. The common reachability constructor lists
every authority body even though this caller only calls mark; neither
observe (which consults the roster) nor finish is called. Isolate the
scratch constructor and keep point lookups, recursive verification,
returned errors and stat checks unchanged. They already explicitly
refresh the deciding group lookup. Full scan keeps its own listing
and damage reporting. Work against clean MA2929 counted listing.

Measure per-object availability and the actual Copy/Restore lifecycle
on small and wide ext4 authority inventories. Verify exact signed
served ranges, component length, fallback on ordinary objects and
independent history metadata. Hold any reduced root-read count until
it is separately proven stable under concurrent publication.
