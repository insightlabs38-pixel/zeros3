# MA3203 · Requalify the four independent passing components together

One optional unforked DF95/96 owner patch for the tested compact
snapshot index (MA3186), non-portable proof without a disposable
frame copy (MA3187), same-snapshot repeat-open reproof (MA3192), and
warm plan-cache inflater reuse (MA3195). No packed cache prototype,
reader advisory experiments, new format or admission policy.

Compose semantic code with one fresh generated producer stamp.
Exercise the real interaction: a regular paged session still
computes exact portable identity without materializing its frame,
then stores that proof; a repeat open can share both compact key
and UUID arrays only after every original page is reread. Test
separate small/opaque/legacy paths, exact goldens, corrupt-page
refusal, concurrent leases, warm plans, race and both Linux builds.
Preserve the companion fuzz-accessor change and exact inverse.
