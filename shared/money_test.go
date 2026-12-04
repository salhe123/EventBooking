package shared

import "testing"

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

func TestLineTotal(t *testing.T) {
	total, err := LineTotal(25000, 4)
	if err != nil || total != 100000 {
		t.Fatalf("total=%d err=%v", total, err)
	}
	if _, err = LineTotal(10, 0); err == nil {
		t.Fatal("expected error for zero quantity")
	}
}
