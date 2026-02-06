package valueobject

import (
	"github.com/google/uuid"
	"reservation/pkg/errors"
)

type ID struct {
	Value uuid.UUID
}

func NewID() ID {
	return ID{Value: uuid.New()}
}

func ParseID(id string) (ID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return ID{}, errors.ValidationFailed.Msg("invalid ID format")
	}
	return ID{Value: parsed}, nil
}

func (i ID) UUID() uuid.UUID {
	return i.Value
}

func (i ID) String() string {
	return i.Value.String()
}

func (i ID) Equals(other ID) bool {
	return i.Value == other.Value
}
