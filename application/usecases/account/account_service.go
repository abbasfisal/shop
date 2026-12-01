package account

import (
	"errors"

	responses "shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
)

type AccountService struct {
	repo repositories.AccountRepositoryInterface
}

func NewAccountService(repo repositories.AccountRepositoryInterface) *AccountService {
	return &AccountService{repo: repo}
}

// ---------------- wishlist ----------------

func (s *AccountService) WishlistAdd(c *gin.Context, customerID, productID uint) domain_err.CustomError {
	if err := s.repo.AddWishlist(c, customerID, productID); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

func (s *AccountService) WishlistRemove(c *gin.Context, customerID, productID uint) domain_err.CustomError {
	if err := s.repo.RemoveWishlist(c, customerID, productID); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

func (s *AccountService) WishlistList(c *gin.Context, customerID uint) ([]entities.Product, domain_err.CustomError) {
	products, err := s.repo.ListWishlistProducts(c, customerID)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return products, domain_err.CustomError{}
}

func (s *AccountService) IsWishlisted(c *gin.Context, customerID, productID uint) bool {
	return s.repo.IsWishlisted(c, customerID, productID)
}

// ---------------- reviews ----------------

func (s *AccountService) ReviewCreate(c *gin.Context, review *entities.Review) domain_err.CustomError {
	if review.Rating < 1 || review.Rating > 5 {
		return domain_err.HandleError(errors.New("invalid rating"), domain_err.IsRequired)
	}
	review.Status = "pending"
	if err := s.repo.CreateReview(c, review); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

func (s *AccountService) ReviewList(c *gin.Context, productID uint) ([]entities.Review, int, float64, domain_err.CustomError) {
	reviews, err := s.repo.ListApprovedReviews(c, productID)
	if err != nil {
		return nil, 0, 0, domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	count, avg := s.repo.ReviewSummary(c, productID)
	return reviews, count, avg, domain_err.CustomError{}
}

// ---------------- addresses ----------------

func (s *AccountService) AddressList(c *gin.Context, customerID uint) ([]entities.Address, domain_err.CustomError) {
	addresses, err := s.repo.ListAddresses(c, customerID)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return addresses, domain_err.CustomError{}
}

// GetAddress loads one of the customer's addresses (addressID 0 = primary).
func (s *AccountService) GetAddress(c *gin.Context, customerID, addressID uint) (*entities.Address, domain_err.CustomError) {
	address, err := s.repo.FindAddress(c, customerID, addressID)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return address, domain_err.CustomError{}
}

func (s *AccountService) AddressDelete(c *gin.Context, customerID, addressID uint) domain_err.CustomError {
	if err := s.repo.DeleteAddress(c, customerID, addressID); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

// AddressUpdate edits an address that belongs to the customer.
func (s *AccountService) AddressUpdate(c *gin.Context, customerID, addressID uint, receiverName, receiverMobile, receiverAddress, receiverPostalCode string) domain_err.CustomError {
	if !util.ValidateIRMobile(receiverMobile) {
		return domain_err.New(domain_err.IRMobileIsInvalid, domain_err.IRMobileIsInvalid, 422)
	}
	if err := s.repo.UpdateAddress(c, customerID, addressID, receiverName, receiverMobile, receiverAddress, receiverPostalCode); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

// ReturnedOrders lists the customer's returned orders (درخواست مرجوعی).
func (s *AccountService) ReturnedOrders(c *gin.Context, customerID uint) ([]*entities.Order, domain_err.CustomError) {
	orders, err := s.repo.ListReturnedOrders(c, customerID)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return orders, domain_err.CustomError{}
}

// ---------------- coupons ----------------

// CouponContext carries everything needed to validate a coupon against a cart.
type CouponContext struct {
	ItemsTotal   int64
	CustomerID   uint
	ProductIDs   []uint
	IsFirstOrder bool
}

// CouponValidate returns the coupon, the computed discount and whether shipping
// is free. A non-zero CustomError.Code means the coupon is not applicable.
func (s *AccountService) CouponValidate(c *gin.Context, code string, ctx CouponContext) (*entities.Coupon, int64, bool, domain_err.CustomError) {
	coupon, err := s.repo.FindCoupon(c, code)
	if err != nil {
		return nil, 0, false, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	if ctx.ItemsTotal < coupon.MinOrderAmount {
		return nil, 0, false, domain_err.HandleError(errors.New("min_order"), domain_err.SomethingWrongHappened)
	}
	if coupon.FirstOrderOnly && !ctx.IsFirstOrder {
		return nil, 0, false, domain_err.HandleError(errors.New("first_order"), domain_err.SomethingWrongHappened)
	}
	if coupon.MaxUsesPerCustomer > 0 &&
		s.repo.CountCustomerCouponUsage(c, coupon.ID, ctx.CustomerID) >= coupon.MaxUsesPerCustomer {
		return nil, 0, false, domain_err.HandleError(errors.New("per_customer"), domain_err.SomethingWrongHappened)
	}
	if !s.repo.CouponCovers(c, coupon, ctx.ProductIDs) {
		return nil, 0, false, domain_err.HandleError(errors.New("scope"), domain_err.SomethingWrongHappened)
	}

	var discount int64
	freeShipping := false
	switch coupon.Type {
	case "percent":
		discount = ctx.ItemsTotal * coupon.Value / 100
		if coupon.MaxDiscount > 0 && discount > coupon.MaxDiscount {
			discount = coupon.MaxDiscount
		}
	case "fixed":
		discount = coupon.Value
	case "free_shipping":
		freeShipping = true
	}
	if discount > ctx.ItemsTotal {
		discount = ctx.ItemsTotal
	}
	return coupon, discount, freeShipping, domain_err.CustomError{}
}

func (s *AccountService) CouponIncrementUse(c *gin.Context, id uint) {
	_ = s.repo.IncrementCouponUse(c, id)
}

// CustomerOrderCount returns how many orders a customer has (for first-order rules).
func (s *AccountService) CustomerOrderCount(c *gin.Context, customerID uint) int {
	return s.repo.CountCustomerOrders(c, customerID)
}

// ---------------- coupon admin ----------------

func (s *AccountService) ListCoupons(c *gin.Context) ([]entities.Coupon, domain_err.CustomError) {
	coupons, err := s.repo.ListCoupons(c)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return coupons, domain_err.CustomError{}
}

func (s *AccountService) GetCoupon(c *gin.Context, id uint) (*entities.Coupon, domain_err.CustomError) {
	coupon, err := s.repo.FindCouponByID(c, id)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return coupon, domain_err.CustomError{}
}

func (s *AccountService) CreateCoupon(c *gin.Context, coupon *entities.Coupon, scopes []entities.CouponScope) domain_err.CustomError {
	if err := s.repo.CreateCoupon(c, coupon, scopes); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

func (s *AccountService) UpdateCoupon(c *gin.Context, coupon *entities.Coupon, scopes []entities.CouponScope) domain_err.CustomError {
	if err := s.repo.UpdateCoupon(c, coupon, scopes); err != nil {
		return domain_err.HandleError(err, domain_err.UpdateWasFailed)
	}
	return domain_err.CustomError{}
}

func (s *AccountService) DeleteCoupon(c *gin.Context, id uint) domain_err.CustomError {
	if err := s.repo.DeleteCoupon(c, id); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

func (s *AccountService) ToggleCoupon(c *gin.Context, id uint) domain_err.CustomError {
	coupon, err := s.repo.FindCouponByID(c, id)
	if err != nil {
		return domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	if err := s.repo.SetCouponActive(c, id, !coupon.Active); err != nil {
		return domain_err.HandleError(err, domain_err.UpdateWasFailed)
	}
	return domain_err.CustomError{}
}

// ---------------- orders ----------------

// OrderCancel lets a customer cancel an order that is still awaiting payment.
func (s *AccountService) OrderCancel(c *gin.Context, customerID, orderID uint) domain_err.CustomError {
	order, err := s.repo.GetOrder(c, customerID, orderID)
	if err != nil {
		return domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	if order.OrderStatus != entities.OrderPending {
		return domain_err.HandleError(errors.New("not_pending"), domain_err.SomethingWrongHappened)
	}
	if err := s.repo.UpdateOrderStatus(c, customerID, orderID, entities.OrderCancelled); err != nil {
		return domain_err.HandleError(err, domain_err.UpdateWasFailed)
	}
	return domain_err.CustomError{}
}

// OrderReturnRequest asks for a return on a delivered/completed order.
func (s *AccountService) OrderReturnRequest(c *gin.Context, customerID, orderID uint) domain_err.CustomError {
	order, err := s.repo.GetOrder(c, customerID, orderID)
	if err != nil {
		return domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	if order.OrderStatus != entities.OrderDelivered && order.OrderStatus != entities.OrderCompleted {
		return domain_err.HandleError(errors.New("not_delivered"), domain_err.SomethingWrongHappened)
	}
	if err := s.repo.UpdateOrderStatus(c, customerID, orderID, entities.OrderUnderReview); err != nil {
		return domain_err.HandleError(err, domain_err.UpdateWasFailed)
	}
	return domain_err.CustomError{}
}

// ---------------- profile summary ----------------

// ProfileSummary is the data the new profile dashboard renders.
type ProfileSummary struct {
	// order-status counters
	OrderCounts responses.ProfileOrderCounts
	// rails
	Wishlist  *responses.HomeProducts
	Frequent  *responses.HomeProducts
	Recent    *responses.HomeProducts
	Comments  *responses.ProfileComments
	Addresses []entities.Address
	// menu + static labels
	Menu *responses.ProfileMenu
}

// ProfileSummary loads everything the profile dashboard needs. Every block is
// defensive: a failing block degrades to an empty list.
func (s *AccountService) ProfileSummary(c *gin.Context, customerID uint) (*ProfileSummary, domain_err.CustomError) {
	summary := &ProfileSummary{
		Menu: responses.DefaultProfileMenu(),
	}

	// order-status counters
	var current, delivered, returned int64
	s.repo.CountOrdersByStatus(c, customerID, []uint{
		entities.OrderPending, entities.OrderConfirmed, entities.OrderPreparing,
		entities.OrderReadyToShip, entities.OrderShipped, entities.OrderInTransit,
	}, &current)
	s.repo.CountOrdersByStatus(c, customerID, []uint{entities.OrderDelivered, entities.OrderCompleted}, &delivered)
	s.repo.CountOrdersByStatus(c, customerID, []uint{entities.OrderReturned}, &returned)
	summary.OrderCounts = responses.ProfileOrderCounts{
		Current:   int(current),
		Delivered: int(delivered),
		Returned:  int(returned),
	}

	// wishlist rail
	if products, err := s.repo.ListWishlistProducts(c, customerID); err == nil {
		summary.Wishlist = responses.ToHomeProductList(products)
	} else {
		summary.Wishlist = &responses.HomeProducts{}
	}

	// frequent purchases (products ordered more than once by this customer)
	if products, err := s.repo.FrequentProducts(c, customerID, 10); err == nil {
		summary.Frequent = responses.ToHomeProducts(products)
	} else {
		summary.Frequent = &responses.HomeProducts{}
	}

	// recently viewed (customer's latest orders' products)
	if products, err := s.repo.RecentProducts(c, customerID, 10); err == nil {
		summary.Recent = responses.ToHomeProducts(products)
	} else {
		summary.Recent = &responses.HomeProducts{}
	}

	// the customer's own comments
	if reviews, err := s.repo.ListCustomerReviews(c, customerID); err == nil {
		summary.Comments = responses.ToProfileComments(reviews)
	} else {
		summary.Comments = &responses.ProfileComments{}
	}

	// addresses
	if addresses, err := s.repo.ListAddresses(c, customerID); err == nil {
		summary.Addresses = addresses
	}

	return summary, domain_err.CustomError{}
}
