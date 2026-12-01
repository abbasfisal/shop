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
		Model(&entities.Product{}).
		Joins("JOIN wishlists w ON w.product_id = products.id AND w.customer_id = ?", customerID).
		Where("products.deleted_at IS NULL").
		Preload("ProductImages").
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

// FindAddress loads one address that belongs to the customer. addressID 0
// returns the customer's first (primary) address — used as the checkout
// fallback when nothing was explicitly picked.
func (r *AccountRepository) FindAddress(c *gin.Context, customerID, addressID uint) (*entities.Address, error) {
	var address entities.Address
	q := r.db.WithContext(c).Where("customer_id = ? AND deleted_at IS NULL", customerID)
	if addressID > 0 {
		q = q.Where("id = ?", addressID)
	}
	if err := q.Order("created_at DESC").First(&address).Error; err != nil {
		return nil, err
	}
	return &address, nil
}

// UpdateAddress edits an address that belongs to the customer.
func (r *AccountRepository) UpdateAddress(c *gin.Context, customerID, addressID uint, receiverName, receiverMobile, receiverAddress, receiverPostalCode string) error {
	return r.db.WithContext(c).
		Model(&entities.Address{}).
		Where("id = ? AND customer_id = ?", addressID, customerID).
		Updates(map[string]interface{}{
			"receiver_name":        receiverName,
			"receiver_mobile":      receiverMobile,
			"receiver_address":     receiverAddress,
			"receiver_postal_code": receiverPostalCode,
		}).Error
}

// ListReturnedOrders returns the customer's orders that were returned.
func (r *AccountRepository) ListReturnedOrders(c *gin.Context, customerID uint) ([]*entities.Order, error) {
	var orders []*entities.Order
	err := r.db.WithContext(c).
		Where("customer_id = ? AND order_status = ?", customerID, entities.OrderReturned).
		Preload("OrderItems").
		Order("created_at DESC").
		Find(&orders).Error
	return orders, err
}

// ---------------- coupons ----------------

func (r *AccountRepository) ListCoupons(c *gin.Context) ([]entities.Coupon, error) {
	var coupons []entities.Coupon
	err := r.db.WithContext(c).Preload("Scopes").Order("created_at DESC").Find(&coupons).Error
	return coupons, err
}

func (r *AccountRepository) FindCouponByID(c *gin.Context, id uint) (*entities.Coupon, error) {
	var coupon entities.Coupon
	if err := r.db.WithContext(c).Preload("Scopes").First(&coupon, id).Error; err != nil {
		return nil, err
	}
	return &coupon, nil
}

func (r *AccountRepository) CreateCoupon(c *gin.Context, coupon *entities.Coupon, scopes []entities.CouponScope) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(coupon).Error; err != nil {
			return err
		}
		for i := range scopes {
			scopes[i].CouponID = coupon.ID
			if err := tx.Create(&scopes[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *AccountRepository) UpdateCoupon(c *gin.Context, coupon *entities.Coupon, scopes []entities.CouponScope) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entities.Coupon{}).Where("id = ?", coupon.ID).
			Select("code", "type", "value", "max_discount", "max_uses", "max_uses_per_customer",
				"first_order_only", "scope_type", "starts_at", "ends_at", "min_order_amount", "active").
			Updates(coupon).Error; err != nil {
			return err
		}
		if err := tx.Where("coupon_id = ?", coupon.ID).Delete(&entities.CouponScope{}).Error; err != nil {
			return err
		}
		for i := range scopes {
			scopes[i].CouponID = coupon.ID
			if err := tx.Create(&scopes[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *AccountRepository) DeleteCoupon(c *gin.Context, id uint) error {
	return r.db.WithContext(c).Delete(&entities.Coupon{}, id).Error
}

func (r *AccountRepository) SetCouponActive(c *gin.Context, id uint, active bool) error {
	return r.db.WithContext(c).Model(&entities.Coupon{}).Where("id = ?", id).
		Update("active", active).Error
}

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

func (r *AccountRepository) CountCustomerOrders(c *gin.Context, customerID uint) int {
	var count int64
	r.db.WithContext(c).Model(&entities.Order{}).
		Where("customer_id = ? AND deleted_at IS NULL", customerID).Count(&count)
	return int(count)
}

func (r *AccountRepository) CountCustomerCouponUsage(c *gin.Context, couponID, customerID uint) int {
	var count int64
	r.db.WithContext(c).Model(&entities.CouponUsage{}).
		Where("coupon_id = ? AND customer_id = ?", couponID, customerID).Count(&count)
	return int(count)
}

// CouponCovers reports whether the coupon scope applies to the given cart
// product ids.
func (r *AccountRepository) CouponCovers(c *gin.Context, coupon *entities.Coupon, productIDs []uint) bool {
	if coupon.ScopeType == "" || coupon.ScopeType == "all" || len(productIDs) == 0 {
		return coupon.ScopeType == "" || coupon.ScopeType == "all"
	}
	var count int64
	switch coupon.ScopeType {
	case "product":
		r.db.WithContext(c).Raw(
			`SELECT COUNT(*) FROM coupon_scopes cs
			 WHERE cs.coupon_id = ? AND cs.scope_type = 'product'
			   AND cs.scope_id IN (?)`,
			coupon.ID, productIDs).Scan(&count)
	case "category":
		r.db.WithContext(c).Raw(
			`SELECT COUNT(*) FROM coupon_scopes cs
			 JOIN products p ON p.id IN (?) AND p.category_id = cs.scope_id
			 WHERE cs.coupon_id = ? AND cs.scope_type = 'category'`,
			productIDs, coupon.ID).Scan(&count)
	case "brand":
		r.db.WithContext(c).Raw(
			`SELECT COUNT(*) FROM coupon_scopes cs
			 JOIN products p ON p.id IN (?) AND p.brand_id = cs.scope_id
			 WHERE cs.coupon_id = ? AND cs.scope_type = 'brand'`,
			productIDs, coupon.ID).Scan(&count)
	default:
		return true
	}
	return count > 0
}

func (r *AccountRepository) RecordCouponUsage(c *gin.Context, couponID, customerID, orderID uint, amount int64) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		usage := entities.CouponUsage{
			CouponID: couponID, CustomerID: customerID, OrderID: orderID, DiscountAmount: amount,
		}
		if err := tx.Create(&usage).Error; err != nil {
			return err
		}
		return tx.Model(&entities.Coupon{}).Where("id = ?", couponID).
			UpdateColumn("used_count", gorm.Expr("used_count + 1")).Error
	})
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

// ---------------- profile summary ----------------

// CountOrdersByStatus counts the customer's orders whose status is in the set.
func (r *AccountRepository) CountOrdersByStatus(c *gin.Context, customerID uint, statuses []uint, out *int64) {
	q := r.db.WithContext(c).Model(&entities.Order{}).
		Where("customer_id = ? AND deleted_at IS NULL", customerID)
	if len(statuses) > 0 {
		q = q.Where("order_status IN ?", statuses)
	}
	q.Count(out)
}

// ListCustomerReviews returns every review the customer wrote (newest first).
func (r *AccountRepository) ListCustomerReviews(c *gin.Context, customerID uint) ([]*entities.Review, error) {
	var reviews []*entities.Review
	err := r.db.WithContext(c).
		Where("customer_id = ? AND deleted_at IS NULL", customerID).
		Order("created_at DESC").
		Find(&reviews).Error
	return reviews, err
}

// FrequentProducts returns the products this customer ordered the most.
func (r *AccountRepository) FrequentProducts(c *gin.Context, customerID uint, limit int) ([]*entities.Product, error) {
	var products []*entities.Product
	err := r.db.WithContext(c).
		Table("products").
		Select("products.*").
		Joins("JOIN order_items oi ON oi.product_id = products.id").
		Joins("JOIN orders o ON o.id = oi.order_id AND o.customer_id = ?", customerID).
		Where("products.deleted_at IS NULL").
		Group("products.id").
		Order("SUM(oi.quantity) DESC, MAX(oi.id) DESC").
		Limit(limit).
		Preload("Category").
		Preload("Brand").
		Preload("ProductImages").
		Find(&products).Error
	return products, err
}

// RecentProducts returns the products of the customer's latest orders.
func (r *AccountRepository) RecentProducts(c *gin.Context, customerID uint, limit int) ([]*entities.Product, error) {
	var products []*entities.Product
	err := r.db.WithContext(c).
		Table("products").
		Select("products.*").
		Joins("JOIN order_items oi ON oi.product_id = products.id").
		Joins("JOIN orders o ON o.id = oi.order_id AND o.customer_id = ?", customerID).
		Where("products.deleted_at IS NULL").
		Group("products.id").
		Order("MAX(o.created_at) DESC").
		Limit(limit).
		Preload("Category").
		Preload("Brand").
		Preload("ProductImages").
		Find(&products).Error
	return products, err
}
