package handlers

import "testing"

func TestCheckoutGrandTotal(t *testing.T) {
	const items, shipping, packaging = uint(183500), uint(49000), uint(0)

	tests := []struct {
		name         string
		discount     uint
		freeShipping bool
		wantShip     uint
		wantGrand    uint
		wantDiscount uint
	}{
		{"no coupon", 0, false, shipping, items + shipping, 0},
		{"fixed coupon", 20000, false, shipping, items + shipping - 20000, 20000},
		{"percent-like coupon", 50000, false, shipping, items + shipping - 50000, 50000},
		{"free shipping coupon", 0, true, 0, items, 0},
		{"free shipping + discount", 30000, true, 0, items - 30000, 30000},
		{"discount larger than total is capped", 999999, false, shipping, 0, items + shipping},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ship, grand, disc := checkoutGrandTotal(items, shipping, packaging, tc.discount, tc.freeShipping)
			if ship != tc.wantShip || grand != tc.wantGrand || disc != tc.wantDiscount {
				t.Fatalf("got (ship=%d grand=%d disc=%d), want (ship=%d grand=%d disc=%d)",
					ship, grand, disc, tc.wantShip, tc.wantGrand, tc.wantDiscount)
			}
		})
	}
}
