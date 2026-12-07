# MA258 full cold optimizer gate
Use MA256 dev and holdout seed stores cloned into scratch, but remove
only each clone's previous plan-cache directory. Compare exact baseline
and official regenerated one-block stored writer over seven paired
rounds, rotating order. Same exact graph/side effects and no growth
in actual ext4 plan file blocks. Logical bytes and graph wall measured
separately. A lab codec improvement alone is insufficient: aim for
at least 5% lower median paired full graph generation time on both
workloads, not a copied warm-rebuild claim. No default unless the
gain dominates the producer-version refill cost.
