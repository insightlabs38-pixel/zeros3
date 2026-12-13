# MA2502: exact portability on the active combined integration source

DF86/DF87 integration branch reached b51a46e774bd71e13486f32218390466a57d5fce while research/next remained unchanged. Fetch the immutable engine with exact Git blob 537af41e4a1f5121cfc9756e4c127202643f7f05 and apply the selected independent audit diffs in separate temporary copies with zero fuzz. This is a structural check only: after selection the branch's generated metadata and affected native tests must be regenerated/requalified on the final combined source. The optional separately-hashed-copy alternative remains a separate policy decision. No writes to either owner/integration branch.

## Result
All five selected independent diffs reapplied with zero fuzz, including the Verify memory bundle and the signed sync bundle. This confirms patch shape compatibility with the active combined code and gives the exact resulting blobs; none of those probes validates a newly combined build or the integrator's eventual mainline. No upstream ref was advanced.

The accompanying integration-root-manifest.json pins 354 source/module blobs on the same immutable intermediate commit for clean local recovery. It does not indicate that this is the final merged or published integration source.
