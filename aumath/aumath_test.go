package aumath_test

import (
	"math"
	"math/big"
	"testing"

	"go.krafteer.com/adventutil/aumath"
	"go.krafteer.com/adventutil/internal/testutil"
)

type myInt int

func TestAbs(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		if got := aumath.Abs(-5); got != 5 {
			t.Fatalf("Abs(-5) = %d", got)
		}
		if got := aumath.Abs(5); got != 5 {
			t.Fatalf("Abs(5) = %d", got)
		}
		if got := aumath.Abs(0); got != 0 {
			t.Fatalf("Abs(0) = %d", got)
		}
	})

	t.Run("fixed widths", func(t *testing.T) {
		if got := aumath.Abs(int8(-42)); got != 42 {
			t.Fatalf("Abs(int8(-42)) = %d", got)
		}
		if got := aumath.Abs(int16(-300)); got != 300 {
			t.Fatalf("Abs(int16(-300)) = %d", got)
		}
		if got := aumath.Abs(int32(-70000)); got != 70000 {
			t.Fatalf("Abs(int32(-70000)) = %d", got)
		}
		if got := aumath.Abs(int64(-5e9)); got != int64(5e9) {
			t.Fatalf("Abs(int64(-5e9)) = %d", got)
		}
	})

	t.Run("named types via ~ constraint", func(t *testing.T) {
		if got := aumath.Abs(myInt(-9)); got != 9 {
			t.Fatalf("Abs(myInt(-9)) = %d", got)
		}
	})

	t.Run("floats", func(t *testing.T) {
		if got := aumath.Abs(-2.5); got != 2.5 {
			t.Fatalf("Abs(-2.5) = %v", got)
		}
		if got := aumath.Abs(float32(-1.5)); got != 1.5 {
			t.Fatalf("Abs(float32(-1.5)) = %v", got)
		}
		if got := aumath.Abs(math.Inf(-1)); !math.IsInf(float64(got), 1) {
			t.Fatalf("Abs(-Inf) = %v", got)
		}
		if got := aumath.Abs(math.NaN()); !math.IsNaN(float64(got)) {
			t.Fatalf("Abs(NaN) = %v", got)
		}
		zero := aumath.Abs(math.Copysign(0, -1))
		if zero != 0 || !math.Signbit(float64(zero)) {
			t.Fatalf("expected documented -0.0 passthrough, got signbit=%v", math.Signbit(float64(zero)))
		}
	})
}

func TestGCD(t *testing.T) {
	if got := aumath.GCD(12, 18); got != 6 {
		t.Fatalf("GCD(12, 18) = %d", got)
	}
	if got := aumath.GCD(-12, 18); got != 6 {
		t.Fatalf("GCD(-12, 18) = %d", got)
	}
	if got := aumath.GCD(12, -18, 30); got != 6 {
		t.Fatalf("GCD(12, -18, 30) = %d", got)
	}
	if got := aumath.GCD(7, 13); got != 1 {
		t.Fatalf("GCD(7, 13) = %d", got)
	}
	if got := aumath.GCD(0, 5); got != 5 {
		t.Fatalf("GCD(0, 5) = %d", got)
	}
	if got := aumath.GCD(0, 0); got != 0 {
		t.Fatalf("GCD(0, 0) = %d", got)
	}
}

func TestLCM(t *testing.T) {
	if got := aumath.LCM(4, 6); got != 12 {
		t.Fatalf("LCM(4, 6) = %d", got)
	}
	if got := aumath.LCM(-4, 6); got != 12 {
		t.Fatalf("LCM(-4, 6) = %d", got)
	}
	if got := aumath.LCM(2, 3, 4); got != 12 {
		t.Fatalf("LCM(2, 3, 4) = %d", got)
	}
	if got := aumath.LCM(1, 1); got != 1 {
		t.Fatalf("LCM(1, 1) = %d", got)
	}
	if got := aumath.LCM(0, 5); got != 0 {
		t.Fatalf("LCM(0, 5) = %d", got)
	}
	if got := aumath.LCM(5, 0, 7); got != 0 {
		t.Fatalf("LCM(5, 0, 7) = %d", got)
	}
}

func TestModPow(t *testing.T) {
	if got := aumath.ModPow(2, 10, 1000); got != 24 {
		t.Fatalf("ModPow(2, 10, 1000) = %d", got)
	}
	if got := aumath.ModPow(2, 0, 7); got != 1 {
		t.Fatalf("ModPow(2, 0, 7) = %d", got)
	}
	if got := aumath.ModPow(5, 3, 1); got != 0 {
		t.Fatalf("ModPow(5, 3, 1) = %d", got)
	}
	if got := aumath.ModPow(-2, 3, 5); got != 2 {
		t.Fatalf("ModPow(-2, 3, 5) = %d", got)
	}
	if got := aumath.ModPow(-3, 2, 5); got != 4 {
		t.Fatalf("ModPow(-3, 2, 5) = %d", got)
	}

	want := int(new(big.Int).Exp(big.NewInt(2), big.NewInt(100), big.NewInt(1_000_000_007)).Int64())
	if got := aumath.ModPow(2, 100, 1_000_000_007); got != want {
		t.Fatalf("ModPow(2, 100, 1e9+7) = %d, want %d", got, want)
	}

	testutil.MustPanic(t, "ModPow mod 0", func() { aumath.ModPow(2, 3, 0) })
	testutil.MustPanic(t, "ModPow negative exponent", func() { aumath.ModPow(2, -1, 7) })
}

func TestModPowNarrowTypes(t *testing.T) {
	want := func(base, exp, mod int64) int64 {
		return new(big.Int).Exp(big.NewInt(base), big.NewInt(exp), big.NewInt(mod)).Int64()
	}
	check := func(name string, got, base, exp, mod int64) {
		t.Helper()
		if w := want(base, exp, mod); got != w {
			t.Fatalf("ModPow(%d, %d, %d) [%s] = %d, want %d", base, exp, mod, name, got, w)
		}
	}
	// mod*mod fits an int64 but not T: narrow types used to wrap silently.
	check("int8", int64(aumath.ModPow(int8(-13), int8(7), int8(100))), -13, 7, 100)
	check("int16", int64(aumath.ModPow(int16(12345), int16(999), int16(30000))), 12345, 999, 30000)
	check("int32", int64(aumath.ModPow(int32(1234567), int32(987654), int32(1_000_000_007))), 1234567, 987654, 1_000_000_007)
	check("int32 negative base", int64(aumath.ModPow(int32(-54321), int32(654321), int32(1_000_000_007))), -54321, 654321, 1_000_000_007)
	check("int64", aumath.ModPow(int64(2), int64(1_000_000_006), int64(1_000_000_007)), 2, 1_000_000_006, 1_000_000_007)
}

func TestDigit(t *testing.T) {
	if got, ok := aumath.Digit(9876654, 10, 4); !ok || got != 6 {
		t.Fatalf("Digit(9876654, 10, 4) = %d, %v", got, ok)
	}
	if got, ok := aumath.Digit(9876654, 10, 1); !ok || got != 9 {
		t.Fatalf("Digit(9876654, 10, 1) = %d, %v", got, ok)
	}
	if got, ok := aumath.Digit(9876654, 10, 7); !ok || got != 4 {
		t.Fatalf("Digit(9876654, 10, 7) = %d, %v", got, ok)
	}
	if got, ok := aumath.Digit(-123, 10, 2); !ok || got != 2 {
		t.Fatalf("Digit(-123, 10, 2) = %d, %v", got, ok)
	}
	if got, ok := aumath.Digit(13, 2, 1); !ok || got != 1 {
		t.Fatalf("Digit(13, 2, 1) = %d, %v", got, ok)
	}
	if got, ok := aumath.Digit(13, 2, 4); !ok || got != 1 {
		t.Fatalf("Digit(13, 2, 4) = %d, %v", got, ok)
	}
	if got, ok := aumath.Digit(0o755, 8, 1); !ok || got != 7 {
		t.Fatalf("Digit(0o755, 8, 1) = %d, %v", got, ok)
	}
	if got, ok := aumath.Digit(0, 10, 1); !ok || got != 0 {
		t.Fatalf("Digit(0, 10, 1) = %d, %v", got, ok)
	}
	if _, ok := aumath.Digit(0, 10, 2); ok {
		t.Fatal("expected false beyond the single digit of 0")
	}
	if _, ok := aumath.Digit(9876654, 10, 8); ok {
		t.Fatal("expected false past the leftmost digit")
	}

	testutil.MustPanic(t, "Digit base 1", func() { aumath.Digit(5, 1, 1) })
	testutil.MustPanic(t, "Digit place 0", func() { aumath.Digit(5, 10, 0) })
	testutil.MustPanic(t, "Digit negative place", func() { aumath.Digit(5, 10, -3) })
}

func TestDigitFromRight(t *testing.T) {
	if got, ok := aumath.DigitFromRight(9876654, 10, 1); !ok || got != 4 {
		t.Fatalf("DigitFromRight(9876654, 10, 1) = %d, %v", got, ok)
	}
	if got, ok := aumath.DigitFromRight(9876654, 10, 4); !ok || got != 6 {
		t.Fatalf("DigitFromRight(9876654, 10, 4) = %d, %v", got, ok)
	}
	if got, ok := aumath.DigitFromRight(9876654, 10, 7); !ok || got != 9 {
		t.Fatalf("DigitFromRight(9876654, 10, 7) = %d, %v", got, ok)
	}
	if got, ok := aumath.DigitFromRight(-123, 10, 3); !ok || got != 1 {
		t.Fatalf("DigitFromRight(-123, 10, 3) = %d, %v", got, ok)
	}
	if got, ok := aumath.DigitFromRight(0, 2, 1); !ok || got != 0 {
		t.Fatalf("DigitFromRight(0, 2, 1) = %d, %v", got, ok)
	}
	if _, ok := aumath.DigitFromRight(0, 2, 2); ok {
		t.Fatal("expected false beyond the single digit of 0")
	}
	if _, ok := aumath.DigitFromRight(9876654, 10, 8); ok {
		t.Fatal("expected false past the last digit")
	}

	testutil.MustPanic(t, "DigitFromRight base 1", func() { aumath.DigitFromRight(5, 1, 1) })
	testutil.MustPanic(t, "DigitFromRight place 0", func() { aumath.DigitFromRight(5, 10, 0) })
}

func TestDigits(t *testing.T) {
	got := aumath.Digits(9876654, 10)
	if want := []int{9, 8, 7, 6, 6, 5, 4}; !slicesEqual(got, want) {
		t.Fatalf("Digits(9876654, 10) = %v", got)
	}
	if !slicesEqual(aumath.Digits(13, 2), []int{1, 1, 0, 1}) {
		t.Fatalf("Digits(13, 2) = %v", aumath.Digits(13, 2))
	}
	if !slicesEqual(aumath.Digits(-987, 10), []int{9, 8, 7}) {
		t.Fatalf("Digits(-987, 10) = %v", aumath.Digits(-987, 10))
	}
	if !slicesEqual(aumath.Digits(0, 2), []int{0}) {
		t.Fatalf("Digits(0, 2) = %v", aumath.Digits(0, 2))
	}

	digits := aumath.Digits(123, 10)
	digits[0] = 9
	if again := aumath.Digits(123, 10); !slicesEqual(again, []int{1, 2, 3}) {
		t.Fatalf("expected fresh data on repeated calls, got %v", again)
	}

	testutil.MustPanic(t, "Digits base 1", func() { aumath.Digits(5, 1) })
}

func slicesEqual[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
