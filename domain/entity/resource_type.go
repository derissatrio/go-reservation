package entity

import (
	"time"
)

type ResourceType struct {
	ID                        int
	Name                      string
	BusinessHoursStart        time.Time
	BusinessHoursEnd          time.Time
	CancellationDeadlineHours int
	ModificationDeadlineHours int
	SlotDurationMinutes       int
	IsActive                  bool
}

func NewResourceType(
	name string,
	businessHoursStart string,
	businessHoursEnd string,
	cancellationDeadlineHours int,
	slotDurationMinutes int,
) (*ResourceType, error) {
	start, err := time.Parse("15:04", businessHoursStart)
	if err != nil {
		return nil, err
	}

	end, err := time.Parse("15:04", businessHoursEnd)
	if err != nil {
		return nil, err
	}

	return &ResourceType{
		Name:                      name,
		BusinessHoursStart:        start,
		BusinessHoursEnd:          end,
		CancellationDeadlineHours: cancellationDeadlineHours,
		ModificationDeadlineHours: 24,
		SlotDurationMinutes:       slotDurationMinutes,
		IsActive:                  true,
	}, nil
}

func ReconstructResourceType(
	id int,
	name string,
	businessHoursStart string,
	businessHoursEnd string,
	cancellationDeadlineHours int,
	modificationDeadlineHours int,
	slotDurationMinutes int,
	isActive bool,
) (*ResourceType, error) {
	start, _ := time.Parse("15:04", businessHoursStart)
	end, _ := time.Parse("15:04", businessHoursEnd)

	return &ResourceType{
		ID:                        id,
		Name:                      name,
		BusinessHoursStart:        start,
		BusinessHoursEnd:          end,
		CancellationDeadlineHours: cancellationDeadlineHours,
		ModificationDeadlineHours: modificationDeadlineHours,
		SlotDurationMinutes:       slotDurationMinutes,
		IsActive:                  isActive,
	}, nil
}
