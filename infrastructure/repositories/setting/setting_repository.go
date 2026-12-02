package setting

import (
	"context"

	"shop/domain/repositories"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SettingRepository struct {
	db *gorm.DB
}

func NewSettingRepository(db *gorm.DB) repositories.SettingRepositoryInterface {
	return &SettingRepository{db: db}
}

// Get returns the stored value for key (gorm.ErrRecordNotFound when missing).
func (r *SettingRepository) Get(ctx context.Context, key string) (string, error) {
	var values []string
	if err := r.db.WithContext(ctx).
		Table("settings").
		Where("key = ?", key).
		Pluck("value", &values).Error; err != nil {
		return "", err
	}
	if len(values) == 0 {
		return "", gorm.ErrRecordNotFound
	}
	return values[0], nil
}

// Set upserts a setting value (insert or update on key conflict).
func (r *SettingRepository) Set(ctx context.Context, key, value string) error {
	return r.db.WithContext(ctx).
		Table("settings").
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "key"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"value":      value,
				"updated_at": gorm.Expr("now()"),
			}),
		}).
		Create(map[string]interface{}{"key": key, "value": value}).Error
}
