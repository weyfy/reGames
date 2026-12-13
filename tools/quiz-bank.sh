#!/bin/bash
# Makes the quiz's bank, games/quiz/bank.tsv, from its snapshot games/quiz/source/ (stage 2; pure, no network).
# Stage 1, which fetches the snapshot, is run by hand: games/quiz/source/tools/README.md.
#
#   tools/quiz-bank.sh write   writes games/quiz/bank.tsv (and its stamp into Page.qml) and says what each rule cost
#   tools/quiz-bank.sh check   writes nothing; fails when the bank is not what the snapshot gives, byte for byte,
#                              or when stage 1's drop rules fail their tiny offline snapshot (source/tools/test_make.py)
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
  write|check) ;;
  *) echo "usage: tools/quiz-bank.sh write|check" >&2; exit 2 ;;
esac
if [ "$1" = check ]; then
  python3 -I games/quiz/source/tools/test_make.py
fi
exec tools/go.sh go run ./games/quiz/bank/cmd "$1"
