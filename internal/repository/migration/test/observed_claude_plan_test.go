package test

import (
	"path/filepath"
	"testing"

	"cpa-usage-keeper/internal/entities"
	"cpa-usage-keeper/internal/repository/migration"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestObservedClaudePlanMigrationKeepsOldAccounts(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "legacy.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	closeMigrationTestDatabase(t, db)
	if err := db.Exec("CREATE TABLE usage_identities (id INTEGER PRIMARY KEY, total_requests INTEGER, plan_type TEXT)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO usage_identities VALUES (1,42,'plus'),(2,0,NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := migration.MarkAllAsApplied(db); err != nil {
		t.Fatal(err)
	}
	run := func() {
		t.Helper()
		if err := db.Exec("DELETE FROM schema_migrations WHERE version = ?", "20261211_observed_claude_plan").Error; err != nil {
			t.Fatal(err)
		}
		if err := migration.Run(db); err != nil {
			t.Fatal(err)
		}
	}
	run()
	if err := db.Exec("UPDATE usage_identities SET observed_plan='pro', plan_observed_at_ns=1234 WHERE id=2").Error; err != nil {
		t.Fatal(err)
	}
	run()
	var rows []entities.UsageIdentity
	if err := db.Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].TotalRequests != 42 || rows[0].PlanType == nil || *rows[0].PlanType != "plus" || rows[0].ObservedPlan != nil || rows[1].ObservedPlan == nil || *rows[1].ObservedPlan != "pro" || rows[1].PlanObservedAtNS == nil || *rows[1].PlanObservedAtNS != 1234 {
		t.Fatalf("migration changed stored data: %+v", rows)
	}
}
