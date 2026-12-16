# MA4234: real selection reversal trades cold archive bytes for retention and warm pain

At the diagnostic read weight 360, the fixed actual base geometry
drops ZN7 on both histories; stock and top-only each retain one.
This costs ext4 allocation: Pythia 13.76→17.88 MB (+30.0%) and
OLMo 15.33→17.58 MB (+14.7%) under both verified chunk-cache settings.

For eight archived 4 KiB probes with verified chunk reuse disabled,
stored pack input moves Pythia 3.33→2.69 MB and OLMo 2.35→0.83 MB.
The archive's 128/512 KiB and whole reads also fall without reuse
on both histories. With the verified cache on, the direction
reverses at both 128/512 KiB: Pythia's 512 KiB cohort rises from
0.82 to 6.39 MB and OLMo's from 1.27 to 2.35 MB. The smaller or
whole scopes do not universally follow the same direction.
Latest signed and archived native bytes remain exact.

These are engine source counters, not cold-device state or elapsed
time. The 360 weight was chosen to expose the crossover, not
recommended for deployment. Default remains unchanged: a uniform
read surcharge would discard a large warm advantage while raising
real retention space. Use cache-state and per-version controls.
