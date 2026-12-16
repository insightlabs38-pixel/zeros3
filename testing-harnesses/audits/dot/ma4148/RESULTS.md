# MA4148: hold the more complex basis guard

DF110/111 owner `aad58753eed8bee18da5e77d9fccb7a55d18a853`.
On the same four chronological public checkpoints per model as MA4118, compare deepest,
shallow preference, strict one-hop cap, and suppressing a sole depth-two selectable basis.
Ordinary and race agree on all 24 cases; the three family witnesses verify exact newest
bytes before and after pruning. These are explicit model-preference fixtures, not defaults.

- **Prune first:** the targeted guard suppressed a candidate for each of three tensors in
  every family. Guard, strict, and deepest all retained 3,170,304 allocated root bytes
  after final prune; shallow retained 5,787,648 OLMo / 4,595,712 Pythia / 5,500,928 Smol.
- **Publish first:** guard suppressed zero candidates. Guard, strict and shallow retained
  4,554,752 OLMo / 3,948,544 Pythia / 4,329,472 Smol versus deepest's
  5,771,264 / 4,579,328 / 5,496,832. That is 14–21% less allocated space and
  28–41% less codec-source input, not a device I/O or latency measure. All three
  still retain more than the 3,170,304-byte independent fresh control from MA4118.

The targeted guard did not improve on the simpler strict policy in either order.
Do not promote it. Next test whether flattening only at retirement can earn back the
extra rewrite and peak disk usage; compare against the unchanged strict policy.
