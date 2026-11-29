package responses

import "shop/domain/entities"

type AttributeValue struct {
	ID             uint
	AttributeID    uint
	AttributeTitle string
	Title          string
	ColorHex       string
	IsActive       bool
}

type AttributeValues struct {
	Data []AttributeValue
}

func ToAttributeValue(attr *entities.AttributeValue) *AttributeValue {
	return &AttributeValue{
		ID:             attr.ID,
		AttributeID:    attr.AttributeID,
		AttributeTitle: attr.AttributeTitle,
		Title:          attr.Value,
		ColorHex:       attr.ColorHex(),
		IsActive:       attr.IsActive,
	}
}

func ToAttributeValues(attrValue []*entities.AttributeValue) *AttributeValues {

	if attrValue == nil {
		return &AttributeValues{}
	}

	var response AttributeValues

	for _, item := range attrValue {
		response.Data = append(response.Data, *ToAttributeValue(item))
	}

	return &response
}
