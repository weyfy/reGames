package reversi

import "time"

// TimesLimit is the tablet's search time at the top level, budget[levels], for the times tool (tools/times).
func TimesLimit() time.Duration { return budget[levels] }
