package storage

import (
	"context"
	"strings"
	"testing"
)

func TestPostgresStoreDoesNotConnect(t *testing.T) {
	const dsn = "postgres://localhost/rtk"
	store := NewPostgres(dsn)
	if store.dsn != dsn {
		t.Fatalf("dsn = %q", store.dsn)
	}
	ctx := context.Background()

	if _, err := store.Import(ctx, []byte(`{"stock":{},"requests":[]}`)); err != ErrNotConnected {
		t.Fatal(err)
	}
	if _, loaded, err := store.State(ctx); loaded || err != ErrNotConnected {
		t.Fatal(loaded, err)
	}
	if _, err := store.Cancel(ctx, "R1"); err != ErrNotConnected {
		t.Fatal(err)
	}
	if _, err := store.Export(ctx); err != ErrNotConnected {
		t.Fatal(err)
	}
	if err := store.Clear(ctx); err != ErrNotConnected {
		t.Fatal(err)
	}
	if _, err := store.History(ctx); err != ErrNotConnected {
		t.Fatal(err)
	}
}

func TestSchemaCoversWarehousesAndJournal(t *testing.T) {
	for _, table := range []string{"dataset", "request", "warehouse_stock", "reservation_source", "operation"} {
		if !strings.Contains(Schema, "CREATE TABLE "+table) {
			t.Fatalf("schema has no table %s", table)
		}
	}
}
