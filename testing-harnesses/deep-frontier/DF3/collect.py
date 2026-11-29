#!/usr/bin/env python3
"""Convert DF3 test events into JSONL with their exact Go subtest context."""

import argparse
import json
import re
import sys


TEST_START = re.compile(r"^=== RUN\s+(TestDF3[^\s]+)")
EVENTS = {
    "DF0READ",
    "DF2INPUT",
    "DF2NAMESPACE",
    "DF2RELATIVE",
    "DF2STORAGE",
    "DF3CARRY",
    "DF3OPT",
    "DF3PACK",
    "DF3READ",
    "DF3REFUSAL",
    "DF3REPACK",
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("log", type=argparse.FileType("r"))
    args = parser.parse_args()
    subtest = ""
    for line in args.log:
        start = TEST_START.match(line)
        if start:
            subtest = start.group(1)
            continue
        event, separator, payload = line.partition(" ")
        if separator and event in EVENTS:
            data = json.loads(payload)
            json.dump({"event": event, "subtest": subtest, **data}, sys.stdout, sort_keys=True)
            sys.stdout.write("\n")


if __name__ == "__main__":
    main()
