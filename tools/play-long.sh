#!/bin/bash
# The whole long play test (helper/play_test.go): every game played at random to its end, with SEEDS seeds per
# option, and the tablet at every level with SEEDS seeds per option, at full time. Three games at once. Then the
# games for two tablets played from both seats (helper/seated_test.go) with 3 x SEEDS seeds, Deep halls together too.
#   tools/play-long.sh            3 seeds
#   tools/play-long.sh 20         20 seeds (several hours: the slowest tablets think seconds by design)
#   tools/play-long.sh 3 chess    one game (a -run pattern of its name)
# ./build.sh test plays every option once with people only, and the fixed cases (seeds that once found a fault) with
# the tablet at full time. The tablet at every option takes 6 min on a busy machine and 17 min at a quarter of a core,
# too long for each build: it runs here.
# "Every level" holds for the board games with a level list of one kind; the other games play the tablet levels
# their driver names (lowest and highest).
set -euo pipefail
cd "$(dirname "$0")/.."
seeds=${1:-3}
game=${2:-}
[[ $seeds =~ ^[1-9][0-9]{0,2}$ ]] || { echo "seeds: a number from 1 to 999" >&2; exit 1; }
[[ $game =~ ^[a-z0-9]{0,24}$ ]] || { echo "game: an id from games.list" >&2; exit 1; }
pattern='TestPlay(EveryGame|AgainstTablet|Seated)'
[ -z "$game" ] || pattern="$pattern/^$game\$"
./build.sh gen
exec tools/go.sh env GAMES_PLAY=long GAMES_PLAY_LEVELS=all GAMES_PLAY_SEEDS="$seeds" \
  go test -count=1 -parallel 3 -timeout 600m -run "$pattern" ./helper/
