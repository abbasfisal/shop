package product

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"regexp"
	"strings"

	"shop/domain/entities"
	"shop/pkg/util"

	"github.com/spf13/viper"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// SyncReadModel builds the flattened product document (product + category + brand
// + images + features + inventories with attributes) and persists it into
// products.read_model (JSONB). It replaces the old MongoDB-based SyncMongo.
// After the JSONB write it upserts the product into Typesense.
func SyncReadModel(c context.Context, db *gorm.DB, productID uint) error {
	var product entities.Product
	productErr := db.WithContext(c).
		Preload("Category").
		Preload("Brand").
		Preload("ProductImages").
		Preload("Features").
		Where("id=?", productID).
		First(&product).
		Error
	if productErr != nil {
		fmt.Println("--- read model build error:", productErr)
		return productErr
	}

	type InventoryWithAttributes struct {
		InventoryID                 uint
		Quantity                    uint
		ReservedStock               uint
		Price                       *uint
		SalePrice                   *uint
		DiscountPrice               *uint
		Status                      string
		AttributeID                 uint
		AttributeTitle              string
		AttributeInputType          string
		AttributeValueID            uint
		AttributeValueTitle         string
		AttributeValueMeta          datatypes.JSON
		ProductInventoryAttributeID uint
	}

	var inventories []InventoryWithAttributes
	serr := db.
		WithContext(c).
		Table("product_variants").
		Select("product_variants.id AS inventory_id, product_variants.stock AS quantity, product_variants.reserved_stock, product_variants.price, product_variants.sale_price, product_variants.discount_price, product_variants.status, attributes.id AS attribute_id, attributes.title AS attribute_title, attributes.input_type AS attribute_input_type, attribute_values.id AS attribute_value_id, attribute_values.value AS attribute_value_title, attribute_values.meta AS attribute_value_meta, variant_attribute_values.id AS product_inventory_attribute_id").
		Joins("LEFT JOIN variant_attribute_values ON product_variants.id = variant_attribute_values.variant_id AND variant_attribute_values.deleted_at IS NULL").
		Joins("LEFT JOIN attribute_values ON variant_attribute_values.attribute_value_id = attribute_values.id AND attribute_values.deleted_at IS NULL").
		Joins("LEFT JOIN attributes ON attribute_values.attribute_id = attributes.id AND attributes.deleted_at IS NULL").
		Where("product_variants.product_id = ? AND product_variants.deleted_at IS NULL", product.ID).
		Scan(&inventories).
		Error

	if serr != nil {
		log.Println("--- read model inventory scan error:", serr)
		return serr
	}

	inventoryMap := make(map[string]entities.Inventory)
	for _, inventory := range inventories {
		key := fmt.Sprintf("%d", inventory.InventoryID)
		if _, exists := inventoryMap[key]; !exists {
			inventoryMap[key] = variantInventory(inventory, product)
		}
		inv := inventoryMap[key]
		inv.Attributes = append(inv.Attributes, entities.InventoryAttributes{
			AttributeID:                 int64(inventory.AttributeID),
			AttributeTitle:              inventory.AttributeTitle,
			AttributeValueID:            int64(inventory.AttributeValueID),
			AttributeValueTitle:         inventory.AttributeValueTitle,
			ProductInventoryAttributeID: int64(inventory.ProductInventoryAttributeID),
			IsColor:                     inventory.AttributeInputType == entities.AttributeInputColor,
			ColorHex:                    attributeValueHex(inventory.AttributeValueMeta),
		})
		inventoryMap[key] = inv
	}

	// pricing semantics (user-confirmed): product_variants.price is the admin-only
	// purchase cost (خرید از عمده‌فروش) and must NEVER reach the storefront.
	// The crossed-out list price is the sale base (products.sale_price /
	// variant.sale_price); the customer pays discount_price when it is a real
	// discount (0 < discount < sale), otherwise the sale base.
	// golden rule: the storefront discount is measured against the sale base,
	// not the purchase cost.
	effectiveSale := int64(product.SalePrice)
	if product.MinPrice > 0 {
		effectiveSale = int64(product.MinPrice)
	}
	discount := int64(0)
	if saleBase := int64(product.SalePrice); saleBase > 0 && effectiveSale > 0 && effectiveSale < saleBase {
		discount = int64(math.Round((float64(saleBase) - float64(effectiveSale)) / float64(saleBase) * 100))
	}

	readModel := entities.ProductReadModel{
		Product: entities.P{
			ID: int64(product.ID),
			Category: entities.C{
				ID:       int64(product.Category.ID),
				ParentID: derefUintToInt64(product.Category.ParentID),
				Title:    product.Category.Title,
				Slug:     product.Category.Slug,
			},
			CategoryID: int64(product.CategoryID),
			Brand: entities.B{
				ID:    int64(product.Brand.ID),
				Title: product.Brand.Title,
				Slug:  product.Brand.Slug,
			},
			BrandID: int64(product.BrandID),
			Title:   product.Title,
			Slug:    product.Slug,
			Sku:     product.Sku,
			Status:  product.Status,
			// OriginalPrice here is the storefront crossed-out base = sale
			// base, NOT the purchase cost (products.original_price is
			// admin-only and must not leak to templates/Typesense).
			OriginalPrice: int64(product.SalePrice),
			SalePrice:     int64(product.SalePrice),
			Discount:      discount,
			MinPrice:      int64(product.MinPrice),
			MaxPrice:      int64(product.MaxPrice),
			Description:   product.Description,
			Images:        entities.Img{Data: transformImages(product.ProductImages)},
			Features:      entities.F{Data: transformFeatures(product.Features)},
			CreatedAt:     product.CreatedAt,
			UpdatedAt:     product.UpdatedAt,
		},
		Inventories: inventoryMap,
	}

	doc, err := json.Marshal(readModel)
	if err != nil {
		log.Println("--- read model marshal error:", err)
		return err
	}

	if err := db.WithContext(c).
		Model(&entities.Product{}).
		Where("id = ?", productID).
		Update("read_model", doc).
		Error; err != nil {
		log.Println("--- update read_model error:", err)
		return err
	}

	// sync the rich document into typesense: upsert while published,
	// delete while draft/archived (realtime search stays consistent).
	// Async (tracked) so HTTP paths never block on the search engine —
	// batch commands flush via util.WaitForTypesence before exiting.
	idStr := fmt.Sprintf("%d", product.ID)
	if product.Status != entities.ProductStatusPublished {
		util.DeleteInTypesenceAsync(c, idStr)
	} else {
		// prefer the PricingService aggregates (Laravel min_price/in_stock);
		// fall back to the variant rows when the cache was not refreshed yet
		var totalStock int64
		for _, inv := range inventoryMap {
			totalStock += inv.Quantity
		}
		if product.TotalStock > 0 {
			totalStock = int64(product.TotalStock)
		}
		inStock := totalStock-int64(product.TotalReserved) > 0
		if product.AvailableStock > 0 || product.TotalStock > 0 {
			inStock = product.InStock
		}

		// effective selling price = min effective variant price (golden rule #5)
		salePrice := product.SalePrice
		if product.MinPrice > 0 {
			salePrice = product.MinPrice
		}
		// discount % against the sale base (never against purchase cost)
		saleDiscount := discount

		categoryTitle := ""
		if product.Category != nil {
			categoryTitle = product.Category.Title
		}
		brandTitle := ""
		if product.Brand != nil {
			brandTitle = product.Brand.Title
		}
		// first product image (relative path) so realtime search can show a thumbnail
		imagePath := ""
		if len(product.ProductImages) > 0 && product.ProductImages[0] != nil {
			imagePath = product.ProductImages[0].Path
		}
		util.UpsertInTypesenceAsync(c, util.UpsertTypesenceProduct{
			ID:          idStr,
			Title:       product.Title,
			Slug:        product.Slug,
			Sku:         product.Sku,
			Description: product.Description,
			Category:    categoryTitle,
			Brand:       brandTitle,
			Image:       imagePath,
			// Typesense crossed-out base = sale base (admin cost excluded)
			OriginalPrice: int64(product.SalePrice),
			SalePrice:     int64(salePrice),
			Discount:      int64(saleDiscount),
			Stock:         totalStock,
			InStock:       inStock,
			Status:        product.Status,
		})
	}

	log.Println("-- update product read_model (jsonb) successfully, product id:", productID)
	return nil
}

// variantInventory resolves one variant's pricing/status for the read model:
// variant.price (purchase cost) is admin-only and ignored here; NULL
// sale_price inherits products.sale_price, discount counts only when it
// is greater than zero and lower than the sale base (golden rule #3).
// Inventory.Price is the crossed-out sale base (NOT the cost) so the
// picker/JS never sees the purchase price.
func variantInventory(row struct {
	InventoryID                 uint
	Quantity                    uint
	ReservedStock               uint
	Price                       *uint
	SalePrice                   *uint
	DiscountPrice               *uint
	Status                      string
	AttributeID                 uint
	AttributeTitle              string
	AttributeInputType          string
	AttributeValueID            uint
	AttributeValueTitle         string
	AttributeValueMeta          datatypes.JSON
	ProductInventoryAttributeID uint
}, product entities.Product) entities.Inventory {
	sale := int64(product.SalePrice)
	if row.SalePrice != nil {
		sale = int64(*row.SalePrice)
	}
	price := sale

	effective := sale
	hasDiscount := false
	// the badge percent is measured against the crossed-out sale base,
	// consistent with the storefront display next to it
	var discountPercent int64
	if row.DiscountPrice != nil && *row.DiscountPrice > 0 && int64(*row.DiscountPrice) < sale {
		effective = int64(*row.DiscountPrice)
		hasDiscount = true
		if sale > 0 && effective < sale {
			discountPercent = int64(math.Round(float64(sale-effective) / float64(sale) * 100))
		}
	}

	available := int64(0)
	if row.Quantity > row.ReservedStock {
		available = int64(row.Quantity - row.ReservedStock)
	}

	return entities.Inventory{
		InventoryID:     int64(row.InventoryID),
		Quantity:        int64(row.Quantity),
		Attributes:      []entities.InventoryAttributes{},
		Price:           price,
		SalePrice:       sale,
		DiscountPrice:   int64(derefUint(row.DiscountPrice)),
		HasDiscount:     hasDiscount,
		DiscountPercent: discountPercent,
		EffectivePrice:  effective,
		Status:          row.Status,
		Available:       available,
	}
}

// attributeValueHex extracts a validated #rrggbb from a meta JSONB value.
func attributeValueHex(meta datatypes.JSON) string {
	if len(meta) == 0 {
		return ""
	}
	var m map[string]string
	if err := json.Unmarshal(meta, &m); err != nil {
		return ""
	}
	hex := strings.TrimSpace(m["hex"])
	matched, _ := regexp.MatchString(`^#[0-9a-fA-F]{6}$`, hex)
	if !matched {
		return ""
	}
	return hex
}

func derefUint(v *uint) uint {
	if v == nil {
		return 0
	}
	return *v
}

func derefUintToInt64(p *uint) int64 {
	if p == nil {
		return 0
	}
	return int64(*p)
}

func transformImages(images []*entities.ProductImages) []entities.ImgData {
	var imgData []entities.ImgData
	for _, img := range images {
		imgData = append(imgData, entities.ImgData{
			ID:           int64(img.ID),
			OriginalPath: img.Path,
			FullPath:     viper.GetString("Upload.Products") + img.Path,
		})
	}
	return imgData
}

func transformFeatures(features []*entities.Feature) []entities.FData {
	var fData []entities.FData
	for _, feature := range features {
		fData = append(fData, entities.FData{
			ID:        int64(feature.ID),
			ProductID: int64(feature.ProductID),
			Title:     feature.Title,
			Value:     feature.Value,
		})
	}
	return fData
}
