package requests

// UpdateCustomerRequest is the admin edit-customer form payload.
type UpdateCustomerRequest struct {
	FirstName string `form:"first_name" binding:"required"`
	LastName  string `form:"last_name"`
	Mobile    string `form:"mobile" binding:"required"`
	Active    bool   `form:"active"`
}