# MA4604: independently run the packed backup holdout on ext4
MA4578 used the temporary filesystem and provided process allocation,
not device endurance or ext4 timing evidence. Reuse the same real
Go payload, signed remote proof, and strict held-out comparisons on
the workspace's ext4. Capture filesystem type and process physical
write counters separately from allocations and logical bytes. Keep
the Go build's temporary space off the workspace. Do not infer
power-loss guarantees or fleet timing from this run.
