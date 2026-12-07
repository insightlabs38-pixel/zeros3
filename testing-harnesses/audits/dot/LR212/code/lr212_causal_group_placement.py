#!/usr/bin/env python3
"""Counterfactual lifetime placement on a bounded, read-only Git trace."""
from __future__ import annotations

import argparse
import collections
import dataclasses
import subprocess


def git(repo, *a, data=None):
    return subprocess.run(["git", "-C", repo, *a], input=data, stdout=subprocess.PIPE,
                          check=True).stdout


def acquire(repo, pin, core, charge_model):
    lines = git(repo, "log", "--first-parent", "--max-count=384", "--format=@%H",
                "--raw", "--no-renames", "--no-abbrev", pin).decode().splitlines()
    commits = []
    group = None
    for row in lines:
        if row.startswith("@"):
            group = []
            commits.append(group)
        elif row.startswith(":") and group is not None and "\t" in row:
            meta, path = row.split("\t", 1)
            fields = meta.split()
            if len(fields) != 5 or (core and ("/" in path or not path.endswith(".go"))):
                continue
            kind, blob = fields[-1][:1], fields[3]
            if kind not in ("A", "M", "D"):
                continue
            group.append((path, blob if kind != "D" else None))
    # Ignore the artificial additions Git reports at a shallow parent boundary.
    if git(repo, "rev-parse", "--is-shallow-repository").strip() == b"true":
        commits = commits[:-1]
    if len(commits) < 30:
        raise RuntimeError("history is too shallow for two chronological windows")
    events = []
    for epoch, commit in enumerate(reversed(commits), 1):
        for path, blob in commit:
            n = 512
            if charge_model == "shape":
                # Model kind-dependent authority record size without fetching blobs.
                n = 4096 if path.endswith(".go") else 512 if path.endswith(".md") else 1024
            events.append((epoch, path, n if blob else None))
    return len(commits), events


@dataclasses.dataclass
class Record:
    path: str
    charge: int
    dead: bool = False


@dataclasses.dataclass
class Group:
    used: int = 0
    blob: list[Record] = dataclasses.field(default_factory=list)

    def add(self, row):
        self.used += row.charge
        self.blob.append(row)


def price(events, capacity, variant):
    future = {}
    nxt = {}
    for i in range(len(events) - 1, -1, -1):
        epoch, path, _ = events[i]
        future[i] = nxt.get(path, epoch + 9999)
        nxt[path] = epoch
    groups = []
    opened = {}
    active = {}
    last = {}
    intervals = collections.defaultdict(list)
    user = carried = reclaimed = victims = peak = 0

    def accept(row, pool):
        g = opened.get(pool)
        if not g or g.used + row.charge > capacity:
            if g is not None:
                groups.append(g)
            g = opened[pool] = Group()
        g.add(row)

    def collect():
        nonlocal carried, reclaimed, victims, groups
        survivors = []
        leftover = []
        for g in groups:
            live = [r for r in g.blob if not r.dead]
            total = sum(r.charge for r in live)
            if total * 10 <= g.used * 7:
                survivors.extend(live)
                carried += total
                reclaimed += g.used - total
                victims += 1
            else:
                leftover.append(g)
        groups = leftover
        for r in survivors:
            accept(r, 9)  # same dedicated rewrite stream for every arm

    prior_epoch = -1
    last_collected = -1
    for i, (epoch, path, n) in enumerate(events):
        if epoch != prior_epoch and epoch // 16 != last_collected:
            collect()
            last_collected = epoch // 16
        prior_epoch = epoch
        if path in active:
            active.pop(path).dead = True
        if path in last:
            intervals[path].append(epoch - last[path])
        last[path] = epoch
        if n is None:
            continue
        row = Record(path, max(96, min(n, 65536)))
        prediction = 9999
        if variant == "last-gap" and intervals[path]:
            prediction = intervals[path][-1]
        elif variant == "avg3" and intervals[path]:
            recent = intervals[path][-3:]
            prediction = sum(recent) // len(recent)
        elif variant == "future":
            prediction = future[i] - epoch
        pool = 0 if variant == "chronological" else (0 if prediction <= 4 else 1 if prediction <= 24 else 2)
        accept(row, pool)
        active[path] = row
        user += row.charge
        peak = max(peak, sum(g.used for g in groups) + sum(g.used for g in opened.values()))
    collect()
    footprint = sum(g.used for g in groups) + sum(g.used for g in opened.values())
    assert footprint == user - reclaimed
    assert sum(r.charge for r in active.values()) <= footprint
    return user, carried, reclaimed, footprint, peak, victims, sum(g.used for g in opened.values())


def main():
    a = argparse.ArgumentParser()
    a.add_argument("repo")
    a.add_argument("commit")
    a.add_argument("--charge", choices=("flat","shape"), default="flat")
    args = a.parse_args()
    print("paths\twindow\tcommits\tevents\tcapacity_B\tvariant\tuser_B\tcarry_B\tfreed_B\tremaining_B\tpeak_B\tvictims\tunsealed_B")
    for core in (False, True):
        n, events = acquire(args.repo, args.commit, core, args.charge)
        half = n // 2
        for tag, seg in (("older", [e for e in events if e[0] <= half]),
                         ("heldout", [e for e in events if e[0] > half])):
            for cap in (4 << 10, 16 << 10, 64 << 10):
                for method in ("chronological", "last-gap", "avg3", "future"):
                    print("root-go" if core else "all", tag, n, len(seg), cap, method,
                          *price(seg, cap, method), sep="\t")


if __name__ == "__main__":
    main()
