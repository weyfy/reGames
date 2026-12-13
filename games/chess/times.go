package chess

import "time"

// TimesLimit is the search's time limit at the top level, levels[len(levels)-1].ms, for the times tool
// (tools/times).
func TimesLimit() time.Duration { return time.Duration(levels[len(levels)-1].ms) * time.Millisecond }
