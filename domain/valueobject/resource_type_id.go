package valueobject

import (
	"reservation/pkg/errors"
)

type ResourceTypeID struct {
	Value int
}

func NewResourceTypeID(id int) (ResourceTypeID, error) {
	if id <= 0 {
		return ResourceTypeID{}, errors.ResourceTypeNotFound.Err()
	}

	return ResourceTypeID{Value: id}, nil
}

func (r ResourceTypeID) Int() int {
	return r.Value
}

func (r ResourceTypeID) Equals(other ResourceTypeID) bool {
	return r.Value == other.Value
}
