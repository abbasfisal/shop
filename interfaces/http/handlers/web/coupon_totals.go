package handlers

// checkoutGrandTotal mirrors the order's grand-total math (see
// HomeRepository.GenerateOrderFromCart) so the shipping page shows exactly what
// the customer will be charged:
//   - free shipping waives the shipping fee,
//   - then the coupon discount is subtracted (never below zero).
//
// It is kept pure so the coupon math can be unit-tested without a database.
func checkoutGrandTotal(items, shipping, packaging, discount uint, freeShipping bool) (shippingFee, grand, discountOut uint) {
	shippingFee = shipping
	grand = items + shipping + packaging
	if freeShipping {
		shippingFee = 0
		grand = items + packaging
	}
	if discount > grand {
		discount = grand
	}
	grand -= discount
	return shippingFee, grand, discount
}
