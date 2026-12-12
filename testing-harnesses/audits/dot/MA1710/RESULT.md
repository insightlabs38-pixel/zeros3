# MA1710: Keep offload reachability binary

Independent patch against DF77/78 at 6f3505b4ce112793e6ea6245bd2485b0f8933416. Apply with patch --fuzz=0 -p1. This patch changes the shared report-preparation path in both preview and apply; it does not change pack or bundle publication, the root observer, or the remote protocol. Apply independently or combine and reseal the generated producer stamp.

- Keep the same cohort observer and live-manifest pinning. Count packs from the verified digest table instead of allocating and decoding textual liveness a second time.
- [MA1709](../MA1709/) found identical complete reports across 28 paired dry runs: roughly 2.52 MB fewer allocated bytes with either loose or packed manifest controls. No remote requests on the dry lane.
- Native qualification: five focused checks and four race checks. Payload-only cold packs remained candidates; the pack containing live manifests remained ineligible. Same signed bodies on both. Existing localhost offload/read/recall/collect and GC-retirement tests passed. Linux amd64/arm64 compiled, and exact zero-fuzz reproduction retained the existing producer checksum table.
