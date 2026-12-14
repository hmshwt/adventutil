package aumath_test

import (
	"testing"

	"go.krafteer.com/adventutil/aumath"
)

func BenchmarkAbs(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = aumath.Abs(-123456)
	}
}

func BenchmarkGCD(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = aumath.GCD(1234567, 7654321)
	}
}

func BenchmarkGCDVariadic(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = aumath.GCD(1234567, 7654321, 987654, 55555)
	}
}

func BenchmarkLCM(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = aumath.LCM(123456, 7890)
	}
}

func BenchmarkModPow(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = aumath.ModPow(2, 1_000_000_006, 1_000_000_007)
	}
}

func BenchmarkDigit(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = aumath.Digit(9876654, 10, 4)
	}
}

func BenchmarkDigitFromRight(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = aumath.DigitFromRight(9876654, 10, 4)
	}
}

func BenchmarkDigits(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = aumath.Digits(9876654, 10)
	}
}
