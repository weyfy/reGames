package yacht

import "time"

// TimesLimit is thinkLimit, the bound of the tablet's thought, for the times tool (tools/times).
func TimesLimit() time.Duration { return thinkLimit }
