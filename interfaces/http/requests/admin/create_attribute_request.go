package requests

import (
	"strings"

	"shop/domain/entities"
)

type CreateAttributeRequest struct {
	Title     string `form:"title" binding:"required"`
	Code      string `form:"code"`
	InputType string `form:"input_type"`
}

// NormalizedCode trims the posted code (empty means "generate attr_<id>").
func (r *CreateAttributeRequest) NormalizedCode() string {
	return strings.TrimSpace(r.Code)
}

// NormalizedInputType defaults an empty/unknown type to plain text.
func (r *CreateAttributeRequest) NormalizedInputType() string {
	if entities.ValidAttributeInputType(r.InputType) {
		return r.InputType
	}
	return entities.AttributeInputText
}
