package utils

// Any - есть хотя бы 1 true.
func Any(bools ...bool) bool {
	for _, b := range bools {
		if b {
			return true
		}
	}
	return false
}

// All - все true.
func All(bools ...bool) bool {
	if len(bools) == 0 {
		return false
	}
	for _, b := range bools {
		if !b {
			return false
		}
	}
	return true
}
