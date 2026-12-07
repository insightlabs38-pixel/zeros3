"""Exhaustive finite model of a cohort admitted at one sealed registry view.

A generation may change because unrelated metadata advanced, a root was released,
or a root was rebound to a different proof. The strict closing-view policy refuses
every changed generation, rather than claiming current membership or silently
retrying on inconsistent views. Failed reads remain failed in this model.
"""
import itertools

old = ("repo", 7, ("r1=proof", "r2=proof"))
changes = ("none", "unrelated", "release1", "release2", "rebind1", "rebind2", "other-repo")
locations = ("before_admission", "during_proof", "after_proof", "after_reply")
assertions = violations_without_close = conservative = accepted = 0

def advance(state, action):
    repo, gen, refs = state
    if action == "none":
        return state
    if action == "other-repo":
        return "other", 7, refs
    if action == "unrelated":
        return repo, gen+1, refs
    ix = int(action[-1])-1
    new = list(refs)
    new[ix] = "" if action.startswith("release") else f"r{ix+1}=other"
    return repo, gen+1, tuple(new)

for l1, l2, a1, a2, good_proof in itertools.product(locations,locations,changes,changes,(False,True)):
    current = old
    admitted = None
    for spot in locations:
        for locus, act in ((l1,a1),(l2,a2)):
            if spot == locus:
                current = advance(current,act)
        if spot == "before_admission":
            admitted = current
            eligible = admitted[0]==old[0] and admitted[2]==old[2]
        if spot == "after_proof":
            observed_end = current
            break
    actual_membership = observed_end[0]==old[0] and observed_end[2]==old[2]
    unguarded = eligible and good_proof
    strict = eligible and good_proof and observed_end[:2]==admitted[:2]
    violations_without_close += unguarded and not actual_membership
    conservative += unguarded and actual_membership and not strict
    if strict:
        assert actual_membership
        accepted += 1
    assertions += 1
print("epochs", assertions, "strict_success",accepted,"admit_only_stale_success",violations_without_close,"strict_conservative_refusal",conservative)
