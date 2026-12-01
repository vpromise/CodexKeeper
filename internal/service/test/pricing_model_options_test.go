package test

import (
	"context"
	"cpa-usage-keeper/internal/cpa/dto/models"
	"cpa-usage-keeper/internal/cpa/dto/response"
	"cpa-usage-keeper/internal/entities"
	keeperservice "cpa-usage-keeper/internal/service"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestPricingModelOptionsHonorsInFlightCancellation(t *testing.T) {
	db := openUsageServiceTestDatabase(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	connection, err := sqlDB.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	beforeWait := sqlDB.Stats().WaitCount
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	provider := keeperservice.NewPricingService(db, emptyPricingCatalogForTest())
	go func() { _, err := provider.ListUsedModels(ctx); done <- err }()
	finished := false
	defer func() {
		cancel()
		_ = connection.Close()
		if !finished {
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Error("model query did not finish after releasing the connection")
			}
		}
	}()
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for sqlDB.Stats().WaitCount == beforeWait {
		select {
		case err := <-done:
			finished = true
			t.Fatalf("model query returned before waiting for the connection: %v", err)
		case <-deadline.C:
			t.Fatal("model query did not wait for the connection")
		case <-tick.C:
		}
	}
	cancel()
	select {
	case err := <-done:
		finished = true
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected canceled model query, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceling the caller did not stop the in-flight model query")
	}
}

func TestPricingModelOptionsExcludeFailedOnlyWithoutHidingCPACatalog(t *testing.T) {
	for _, offline := range []bool{false, true} {
		t.Run(map[bool]string{true: "offline", false: "catalog"}[offline], func(t *testing.T) {
			db := openUsageServiceTestDatabase(t)
			for _, event := range []entities.UsageEvent{{EventKey: "ok", Model: "local", Failed: false}, {EventKey: "typo", Model: "typo", Failed: true}, {EventKey: "listed", Model: "catalog-only", Failed: true}} {
				if err := db.Create(&event).Error; err != nil {
					t.Fatal(err)
				}
			}
			fetcher := stubModelsFetcher{result: &response.ModelsResult{Payload: models.ModelsResponse{Data: []models.ModelInfo{{ID: "catalog-only"}}}}}
			want := []string{"catalog-only", "local"}
			if offline {
				fetcher.err = errors.New("offline")
				want = []string{"local"}
			}
			got, err := keeperservice.NewPricingService(db, emptyPricingCatalogForTest(), fetcher).ListUsedModels(context.Background())
			if err != nil || !slices.Equal(got, want) {
				t.Fatalf("got %v, %v; want %v", got, err, want)
			}
		})
	}
}
