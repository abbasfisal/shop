package setting

import (
	"context"

	"shop/domain/repositories"
)

type SettingService struct {
	repo repositories.SettingRepositoryInterface
}

func NewSettingService(repo repositories.SettingRepositoryInterface) *SettingService {
	return &SettingService{repo: repo}
}

// StoriesEnabled reports the global «نمایش استوری‌ها» switch. Defaults to true
// when the row is missing (fail-open).
func (s *SettingService) StoriesEnabled(ctx context.Context) bool {
	v, err := s.repo.Get(ctx, "stories_enabled")
	if err != nil {
		return true
	}
	return v != "0"
}

// SetStoriesEnabled turns the storefront story strip on/off.
func (s *SettingService) SetStoriesEnabled(ctx context.Context, enabled bool) error {
	val := "0"
	if enabled {
		val = "1"
	}
	return s.repo.Set(ctx, "stories_enabled", val)
}

// Get returns the raw stored value for key (gorm.ErrRecordNotFound when missing).
func (s *SettingService) Get(ctx context.Context, key string) (string, error) {
	return s.repo.Get(ctx, key)
}

// Set upserts a raw setting value.
func (s *SettingService) Set(ctx context.Context, key, value string) error {
	return s.repo.Set(ctx, key, value)
}
