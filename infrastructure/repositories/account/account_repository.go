package account

import (
	"errors"
	"time"

	"shop/domain/entities"
	"shop/domain/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) repositories.AccountRepositoryInterface {
	return &AccountRepository{db: db}
}

// ---------------- wishlist ----------------

func (r *AccountRepository) AddWishlist(c *gin.Context, customerID, productID uint) error {
	w := entities.Wishlist{CustomerID: customerID, ProductID: productID}
	// ignore duplicate (unique constraint) — treat as success
	err := r.db.WithContext(c).Where("customer_id = ? AND product_id = ?", customerID, productID).
		FirstOrCreate(&w).Error
	return err
}

func (r *AccountRepository) RemoveWishlist(c *gin.Context, customerID, productID uint) error {
	return r.db.WithContext(c).
		Where("customer_id = ? AND product_id = ?", customerID, productID).
		Delete(&entities.Wishlist{}).Error
}

func (r *AccountRepository) ListWishlist(c *gin.Context, customerID uint) ([]entities.Wishlist, error) {
	var items []entities.Wishlist
	err := r.db.WithContext(c).Where("customer_id = ?", customerID).
		Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *AccountRepository) IsWishlisted(c *gin.Context, customerID, productID uint) bool {
	var count int64
	r.db.WithContext(c).Model(&entities.Wishlist{}).
		Where("customer_id = ? AND product_id = ?", customerID, productID).Count(&count)
	return count > 0
}

func (r *AccountRepository) ListWishlistProducts(c *gin.Context, customerID uint) ([]entities.Product, error) {
	var products []entities.Product
	err := r.db.WithContext(c).
		Table("products").
		Joins("JOIN wishlists w ON w.product_id = products.id AND w.customer_id = ?", customerID).
		Where("products.deleted_at IS NULL").
		Order("w.created_at DESC").
		Find(&products).Error
	return products, err
}

// ---------------- reviews ----------------

func (r *AccountRepository) CreateReview(c *gin.Context, review *entities.Review) error {
	return r.db.WithContext(c).Create(review).Error
}

func (r *AccountRepository) ListApprovedReviews(c *gin.Context, productID uint) ([]entities.Review, error) {
	var reviews []entities.Review
	err := r.db.WithContext(c).
		Where("product_id = ? AND status = ? AND deleted_at IS NULL", productID, "approved").
		Order("created_at DESC").Find(&reviews).Error
	return reviews, err
}

func (r *AccountRepository) ReviewSummary(c *gin.Context, productID uint) (int, float64) {
	var count int64
	var avg float64
	r.db.WithContext(c).Model(&entities.Review{}).
		Where("product_id = ? AND status = ? AND deleted_at IS NULL", productID, "approved").
		Select("COUNT(*) AS count, COALESCE(AVG(rating),0) AS avg").
		Row().Scan(&count, &avg)
	return int(count), avg
}

// ---------------- addresses ----------------

func (r *AccountRepository) ListAddresses(c *gin.Context, customerID uint) ([]entities.Address, error) {
	var addresses []entities.Address
	err := r.db.WithContext(c).Where("customer_id = ? AND deleted_at IS NULL", customerID).
		Order("created_at DESC").Find(&addresses).Error
	return addresses, err
}

func (r *AccountRepository) DeleteAddress(c *gin.Context, customerID, addressID uint) error {
	return r.db.WithContext(c).
		Where("id = ? AND customer_id = ?", addressID, customerID).
		Delete(&entities.Address{}).Error
}

// ---------------- coupons ----------------

func (r *AccountRepository) FindCoupon(c *gin.Context, code string) (*entities.Coupon, error) {
	var coupon entities.Coupon
	if err := r.db.WithContext(c).
		Where("code = ? AND active = TRUE AND deleted_at IS NULL", code).
		First(&coupon).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	if coupon.StartsAt != nil && now.Before(*coupon.StartsAt) {
		return nil, errors.New("not_started")
	}
	if coupon.EndsAt != nil && now.After(*coupon.EndsAt) {
		return nil, errors.New("expired")
	}
	if coupon.MaxUses > 0 && coupon.UsedCount >= coupon.MaxUses {
		return nil, errors.New("max_uses")
	}
	return &coupon, nil
}

func (r *AccountRepository) IncrementCouponUse(c *gin.Context, id uint) error {
	return r.db.WithContext(c).Model(&entities.Coupon{}).Where("id = ?", id).
		UpdateColumn("used_count", gorm.Expr("used_count + 1")).Error
}

// ---------------- orders ----------------

func (r *AccountRepository) GetOrder(c *gin.Context, customerID, orderID uint) (*entities.Order, error) {
	var order entities.Order
	if err := r.db.WithContext(c).
		Where("id = ? AND customer_id = ?", orderID, customerID).
		First(&order).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *AccountRepository) UpdateOrderStatus(c *gin.Context, customerID, orderID uint, status uint) error {
	res := r.db.WithContext(c).Model(&entities.Order{}).
		Where("id = ? AND customer_id = ?", orderID, customerID).
		Update("order_status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}