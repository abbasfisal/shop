package repositories

import "context"

// SettingRepositoryInterface is a tiny key/value store for global settings.
type SettingRepositoryInterface interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
}
