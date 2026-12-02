package math

// Abs returns the absolute value of x.
func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Delta returns the delta of x.
// Cases:
//
// x is positive, returns 1
//
// x is negative, returns -1
//
// x is 0, returns 0
func Delta(x int) int {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

// ForwardSteps returns how many steps it takes to move forward from position
// from to position to on a ring of the given size.
// The result is always in [1, size]: if from equals to, a full lap is needed.
// Positions outside [0, size] are wrapped onto the ring.
func ForwardSteps(from, to, size int) int {
	return Mod(to-from-1, size) + 1
}

// Mod returns a modulo m, always in [0, m), unlike Go's % which keeps the sign of a.
func Mod(a, m int) int {
	return (a%m + m) % m
}
