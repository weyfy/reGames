#!/bin/sh
# Deletes old installs of one app from a tablet's retired folder and keeps the newest ones.
#   prune-retired.sh DIR ID KEEP
#     DIR   the retired folder (install.sh: /home/root/appload-retired)
#     ID    the app's id (gamespaper)
#     KEEP  how many of the newest old installs stay (1 or more)
# Only real folders named ID-YYYY-MM-DD-HHMM directly in DIR count, the name install.sh gives an old
# install. Every other name in DIR stays, also a link with such a name. install.sh sends this file to
# the tablet's shell after a good install; it prints one line per folder it deleted.
set -eu
[ $# -eq 3 ] || { echo "usage: prune-retired.sh DIR ID KEEP" >&2; exit 2; }
dir=$1 id=$2 keep=$3
case "$id" in ''|*[!a-z0-9]*) echo "prune-retired.sh: not an app id: $id" >&2; exit 2 ;; esac
case "$keep" in ''|*[!0-9]*) echo "prune-retired.sh: not a count: $keep" >&2; exit 2 ;; esac
[ "$keep" -ge 1 ] || { echo "prune-retired.sh: the count must be 1 or more" >&2; exit 2; }
[ -d "$dir" ] || exit 0
cd "$dir"
n=0
# The names sort by their date and time, so the newest come first.
for d in $(ls -1d "$id"-[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]-[0-9][0-9][0-9][0-9] 2>/dev/null | sort -r); do
  [ -d "$d" ] && [ ! -L "$d" ] || continue
  n=$((n + 1))
  [ "$n" -gt "$keep" ] || continue
  rm -rf -- "./$d"
  echo "deleted the old install $dir/$d"
done
