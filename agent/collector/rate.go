package collector

// delta returns cur-prev for a kernel counter, or 0 if the counter went
// backwards. Counters are unsigned, so a plain subtraction after a reset (an
// interface recreated, a container restarted) would wrap to a huge number.
func delta(cur, prev uint64) uint64 {
	if cur < prev {
		return 0
	}
	return cur - prev
}

// perSecond converts a counter change into a rate.
func perSecond(cur, prev uint64, elapsed float64) uint64 {
	if elapsed <= 0 {
		return 0
	}
	return uint64(float64(delta(cur, prev)) / elapsed)
}
