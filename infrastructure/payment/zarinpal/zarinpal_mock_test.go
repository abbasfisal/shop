package zarinpal

import "testing"

func TestMockGatewayCompletesOrderFlow(t *testing.T) {
	z := NewMock()
	if !z.Mock {
		t.Fatal("NewMock must set Mock=true")
	}

	callback := "http://127.0.0.1:8010/checkout/payment/verify"
	paymentURL, authority, status, err := z.NewPaymentRequest(50000, callback, "order 1", "", "09120000000")
	if err != nil {
		t.Fatalf("NewPaymentRequest mock error: %v", err)
	}
	if status != 100 {
		t.Fatalf("want status 100, got %d", status)
	}
	if authority == "" {
		t.Fatal("authority must not be empty")
	}
	// the mock payment URL must point back at the callback with the authority,
	// exactly like a real bank redirect.
	if paymentURL == "" || !contains(paymentURL, "Authority="+authority) {
		t.Fatalf("paymentURL %q must carry Authority=%s", paymentURL, authority)
	}

	verified, refID, vStatus, vErr := z.PaymentVerification(50000, authority)
	if vErr != nil {
		t.Fatalf("PaymentVerification mock error: %v", vErr)
	}
	if !verified || vStatus != 100 || refID == "" {
		t.Fatalf("mock verification must succeed: verified=%v status=%d refID=%q", verified, vStatus, refID)
	}
}

func TestMockGatewayEmptyCallbackFallsBack(t *testing.T) {
	z := NewMock()
	paymentURL, _, status, err := z.NewPaymentRequest(1000, "", "d", "", "")
	if err != nil || status != 100 {
		t.Fatalf("err=%v status=%d", err, status)
	}
	if !contains(paymentURL, "/checkout/payment/verify") {
		t.Fatalf("empty callback should fall back to /checkout/payment/verify, got %q", paymentURL)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
