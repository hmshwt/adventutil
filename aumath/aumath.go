// Package aumath provides basic constants and mathematical functions.
// The au in name stands for adventutilmath and is chosen to avoid conflict with stdlib math
package aumath

// Signed constrains the integer helpers in this package to signed integer
// types. Floats stay in Abs, which keeps its own wider constraint.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Abs returns the absolute value of x.
//
// Fixed-width caveats: for the most negative value of an integer type (e.g.
// math.MinInt or int8(-128)) the negation overflows and x is returned
// unchanged, and for floating point Abs(-0.0) returns -0.0 rather than +0.0.
// Both cases are irrelevant for puzzle inputs.
func Abs[T ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

// GCD returns the greatest common divisor of a, b, and all rest as a
// non-negative value. Arguments may be negative; GCD(0, 0) is 0.
func GCD[T Signed](a, b T, rest ...T) T {
	g := gcd2(Abs(a), Abs(b))
	for _, v := range rest {
		g = gcd2(g, Abs(v))
	}
	return g
}

// LCM returns the least common multiple of a, b, and all rest as a
// non-negative value. It is 0 when any argument is 0. The intermediate
// division before the multiplication delays overflow, but a result that
// does not fit in T still wraps silently, like Abs over the int minimum.
func LCM[T Signed](a, b T, rest ...T) T {
	l := lcm2(Abs(a), Abs(b))
	for _, v := range rest {
		l = lcm2(l, Abs(v))
	}
	return l
}

// ModPow returns base**exp modulo mod. Negative bases are reduced into
// range first, so the result is always in [0, mod). It panics when mod is
// not positive or exp is negative (modular inverses are out of scope).
//
// Precondition: mod must be small enough that mod*mod fits in an int (on
// 64-bit platforms mod <= 3037000499); larger mods silently wrap, like Abs
// over the int minimum.
// ModPow returns base**exp modulo mod. Negative bases are reduced into
// range first, so the result is always in [0, mod). It panics when mod is
// not positive or exp is negative (modular inverses are out of scope).
//
// Precondition for every type: mod must be small enough that mod*mod fits
// in an int64 (mod <= 3037000499); the multiply/mod steps run in int64
// intermediates, so int8 through int64 are all exact under the same bound.
// Larger mods silently wrap, like Abs over the int minimum.
func ModPow[T Signed](base, exp, mod T) T {
	if mod <= 0 {
		panic("aumath.ModPow: mod must be positive")
	}
	if exp < 0 {
		panic("aumath.ModPow: exponent must be non-negative")
	}
	if mod == 1 {
		return 0
	}
	m := int64(mod)
	result := int64(1)
	b := int64(base % mod)
	if b < 0 {
		b += m
	}
	for e := int64(exp); e > 0; {
		if e&1 == 1 {
			result = result * b % m
		}
		e >>= 1
		if e > 0 {
			b = b * b % m
		}
	}
	return T(result)
}

// Digit returns the digit of num in the given base at the 1-based place
// counting from the left as the number is written:
//
//	aumath.Digit(9876654, 10, 4) // 6
//
// It returns the zero value and false when the number has no digit there;
// there are no infinite leading zeros. Negative numbers use their absolute
// value, so the digits of the most negative value of a type are undefined,
// like Abs. The base must be at least 2 and place at least 1; both panic
// otherwise.
func Digit[T Signed](num T, base, place int) (T, bool) {
	if base < 2 {
		panic("aumath.Digit: base must be at least 2")
	}
	if place < 1 {
		panic("aumath.Digit: place must be at least 1")
	}
	v := Abs(num)
	digits := digitCount(v, T(base))
	if place > digits {
		return 0, false
	}
	for i := 0; i < digits-place; i++ {
		v /= T(base)
	}
	return v % T(base), true
}

// DigitFromRight returns the digit of num in the given base at the 1-based
// place counting from the right (place 1 is the last digit). It returns the
// zero value and false when the number has no digit there. All other
// conventions match Digit.
func DigitFromRight[T Signed](num T, base, place int) (T, bool) {
	if base < 2 {
		panic("aumath.DigitFromRight: base must be at least 2")
	}
	if place < 1 {
		panic("aumath.DigitFromRight: place must be at least 1")
	}
	v := Abs(num)
	if v == 0 {
		return 0, place == 1
	}
	for i := 1; i < place; i++ {
		v /= T(base)
	}
	if v == 0 {
		return 0, false
	}
	return v % T(base), true
}

// Digits returns the digits of num in the given base, most significant
// first, in the order the number is written:
//
//	aumath.Digits(9876654, 10) // [9 8 7 6 6 5 4]
//
// Conventions match Digit; the slice is fresh data the caller may modify.
func Digits[T Signed](num T, base int) []T {
	if base < 2 {
		panic("aumath.Digits: base must be at least 2")
	}
	v := Abs(num)
	digits := digitCount(v, T(base))
	out := make([]T, digits)
	for i := digits - 1; i >= 0; i-- {
		out[i] = v % T(base)
		v /= T(base)
	}
	return out
}

func digitCount[T Signed](v, base T) int {
	if v == 0 {
		return 1
	}
	n := 0
	for v > 0 {
		v /= base
		n++
	}
	return n
}

func gcd2[T Signed](a, b T) T {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm2[T Signed](a, b T) T {
	if a == 0 || b == 0 {
		return 0
	}
	return a / gcd2(a, b) * b
}
