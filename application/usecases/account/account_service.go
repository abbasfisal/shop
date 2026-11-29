package account

import (
	"errors"

	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/domain/repositories"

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

func (s *AccountService) AddressDelete(c *gin.Context, customerID, addressID uint) domain_err.CustomError {
	if err := s.repo.DeleteAddress(c, customerID, addressID); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}

// ---------------- coupons ----------------

// CouponValidate returns the coupon and the computed discount for an items total.
func (s *AccountService) CouponValidate(c *gin.Context, code string, itemsTotal int64) (*entities.Coupon, int64, domain_err.CustomError) {
	coupon, err := s.repo.FindCoupon(c, code)
	if err != nil {
		return nil, 0, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	if itemsTotal < coupon.MinOrderAmount {
		return nil, 0, domain_err.HandleError(errors.New("min_order"), domain_err.SomethingWrongHappened)
	}
	var discount int64
	if coupon.Type == "percent" {
		discount = itemsTotal * coupon.Value / 100
	} else {
		discount = coupon.Value
	}
	if discount > itemsTotal {
		discount = itemsTotal
	}
	return coupon, discount, domain_err.CustomError{}
}

func (s *AccountService) CouponIncrementUse(c *gin.Context, id uint) {
	_ = s.repo.IncrementCouponUse(c, id)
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