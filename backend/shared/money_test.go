package shared

import (
	"math"
	"testing"
)

const mathMax = int64(math.MaxInt64)

func TestPlatformFee(t *testing.T) {
	fee, err := PlatformFee(10000, 500)
	if err != nil || fee != 500 {
		t.Fatalf("fee=%d err=%v", fee, err)
	}
	fee, err = PlatformFee(1, 500)
	if err != nil || fee != 0 {
		t.Fatalf("small fee=%d err=%v", fee, err)
	}
	if _, err = PlatformFee(100, 10001); err == nil {
		t.Fatal("expected error for fee above 100 percent")
	}
	if _, err = PlatformFee(-1, 500); err == nil {
		t.Fatal("expected error for negative gross")
	}
}

func TestAdd(t *testing.T) {
	sum, err := Add(40, 2)
	if err != nil || sum != 42 {
		t.Fatalf("sum=%d err=%v", sum, err)
	}
	if _, err = Add(mathMax, 1); err == nil {
		t.Fatal("expected overflow")
	}
}

func TestLineTotal(t *testing.T) {
	total, err := LineTotal(25000, 4)
	if err != nil || total != 100000 {
		t.Fatalf("total=%d err=%v", total, err)
	}
	if _, err = LineTotal(10, 0); err == nil {
		t.Fatal("expected error for zero quantity")
	}
}
