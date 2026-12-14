package migration

import (
	"fmt"

	"cpa-usage-keeper/internal/entities"
	"gorm.io/gorm"
)

func addObservedClaudePlan(tx *gorm.DB) error {
	model := &entities.UsageIdentity{}
	if !tx.Migrator().HasTable(model) {
		return nil
	}
	for _, field := range []string{"ObservedPlan", "PlanObservedAtNS"} {
		if !tx.Migrator().HasColumn(model, field) {
			if err := tx.Migrator().AddColumn(model, field); err != nil {
				return fmt.Errorf("add usage identity field %s: %w", field, err)
			}
		}
	}
	return nil
}
