#!/bin/sh
# The authentic workload of the DF226 lab: this repository's history as event lines, oldest first.
# A commit is "UNIXTIME AUTHOR SUBJECT", its file counts ("ADDED<TAB>REMOVED<TAB>PATH") go on with it, as a stack trace does.
# usage: code/gitlog.sh REPO > gitlog.txt   (the lab used every ref of insightlabs38-pixel/zeros3 as fetched on 2026-12-27)
git -C "${1:-.}" log --all --reverse --date-order --numstat --format='%ct %an %s' | grep -v '^$'
