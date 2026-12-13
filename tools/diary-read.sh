#!/bin/bash
# Copies the play diary (docs/diary.md) from a tablet into a folder on this machine: the files _diary.jsonl and
# _diary.1.jsonl from the app's data folder, and nothing else. It reads, writes nothing on the tablet, and says so
# when the tablet keeps no diary. Run it only on the owner's word: the diary is the tablet's, read with leave.
#   tools/diary-read.sh <ssh-alias> <folder>
# <ssh-alias>: the tablet's name in ~/.ssh/config (USB or the home network). Then: tools/diary-report <folder>.
set -euo pipefail
if [ $# -ne 2 ]; then
  echo "usage: tools/diary-read.sh <ssh-alias> <folder>" >&2
  exit 2
fi
host=$1 dest=$2
[[ $host =~ ^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$ ]] || { echo "diary-read: '$host' is not an ssh alias" >&2; exit 2; }
data=/home/root/.local/share/gamespaper # the helper's data folder (helper/main.go, defaultDir)
mkdir -p "$dest"
found=0
for name in _diary.jsonl _diary.1.jsonl; do
  tmp=$(mktemp "$dest/.diary-read.XXXXXX")
  # A plain file only (no link), at most 2 MB; exit 3: there is none.
  set +e
  ssh -o BatchMode=yes -o ConnectTimeout=10 -- "$host" \
    "f=$data/$name; if [ -f \"\$f\" ] && [ ! -L \"\$f\" ]; then head -c 2097152 \"\$f\"; else exit 3; fi" > "$tmp"
  rc=$?
  set -e
  case $rc in
  0)
    mv -f "$tmp" "$dest/$name"
    echo "copied $name: $(wc -c < "$dest/$name") bytes"
    found=1 ;;
  3)
    rm -f "$tmp" ;;
  *)
    rm -f "$tmp"
    echo "diary-read: could not read $name from $host (ssh exit $rc)" >&2
    exit 1 ;;
  esac
done
if [ $found -eq 0 ]; then
  echo "No diary on $host: it is off, was deleted, or this build has none (DIARY=1 ./build.sh makes one)."
fi
