# LR908: True incumbent dispatch control for selected padding gates

Earlier within-build stock arms still used a function-valued
chunker dispatch required by the experimental selector. Use
a true stock build with only the same pipeline receipt counter,
and a second build with the conservative 4/8 guard and direct
calls on each dispatch branch. Compare A/B/A as independently
compiled binaries, three times on all four full exact raw/gzip
inputs, using fresh stores. Confirm exact bytes and physical
identities and race the candidate. No signature change,
publish no default and evaluate compressed controls explicitly.
