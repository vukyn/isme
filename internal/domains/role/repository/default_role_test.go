package repository

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/vukyn/isme/internal/domains/role/models"
	"github.com/vukyn/isme/internal/testdb"

	pkgErr "github.com/vukyn/kuery/http/errors"

	"github.com/uptrace/bun"
)

func insertRole(t *testing.T, db *bun.DB, id, appID string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO roles (id, app_id, code, name) VALUES (?, ?, ?, ?)`, id, appID, id, id); err != nil {
		t.Fatalf("insert role %s: %v", id, err)
	}
}

// assertDefaults compares the ids of every live default role, ordered by id.
func assertDefaults(t *testing.T, db *bun.DB, want ...string) {
	t.Helper()
	got := []string{}
	err := db.NewSelect().TableExpr("roles").Column("id").
		Where("is_default").Where("deleted_at IS NULL").Order("id ASC").
		Scan(context.Background(), &got)
	if err != nil {
		t.Fatalf("read defaults: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("default roles: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("default roles: got %v, want %v", got, want)
		}
	}
}

func TestSetAndClearDefault(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	roleRepository := NewRepository(db)

	insertApp(t, db, "app_a", "a", nil)
	insertApp(t, db, "app_b", "b", nil)
	insertRole(t, db, "a1", "app_a")
	insertRole(t, db, "a2", "app_a")
	insertRole(t, db, "b1", "app_b")

	set := func(appID, id string) {
		t.Helper()
		if err := roleRepository.SetDefault(ctx, appID, id); err != nil {
			t.Fatalf("SetDefault(%s) error = %v", id, err)
		}
	}
	clearDefault := func(id string) {
		t.Helper()
		if err := roleRepository.ClearDefault(ctx, id); err != nil {
			t.Fatalf("ClearDefault(%s) error = %v", id, err)
		}
	}

	set("app_a", "a1")
	set("app_a", "a1") // idempotent
	assertDefaults(t, db, "a1")

	set("app_b", "b1")
	set("app_a", "a2") // replaces a1, leaves the other app alone
	assertDefaults(t, db, "a2", "b1")

	items, err := roleRepository.List(ctx, models.ListRequest{AppID: "app_a"})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	for _, item := range items {
		if item.IsDefault != (item.ID == "a2") {
			t.Errorf("list item %s: is_default = %v", item.ID, item.IsDefault)
		}
	}

	clearDefault("a1") // not the default: must not touch a2
	assertDefaults(t, db, "a2", "b1")
	clearDefault("a2")
	clearDefault("a2") // idempotent
	assertDefaults(t, db, "b1")
}

func TestSetDefaultAfterDefaultDeleted(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	roleRepository := NewRepository(db)

	insertApp(t, db, "app_a", "a", nil)
	insertRole(t, db, "a1", "app_a")
	insertRole(t, db, "a2", "app_a")

	if err := roleRepository.SetDefault(ctx, "app_a", "a1"); err != nil {
		t.Fatalf("SetDefault() error = %v", err)
	}
	if err := roleRepository.SoftDelete(ctx, "a1"); err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}
	assertDefaults(t, db)
	if err := roleRepository.SetDefault(ctx, "app_a", "a2"); err != nil {
		t.Fatalf("SetDefault() after delete error = %v", err)
	}
	assertDefaults(t, db, "a2")
}

// A target that is gone, or owned by another app, fails without unmarking the
// current default.
func TestSetDefaultMissingTargetKeepsPrevious(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	roleRepository := NewRepository(db)

	insertApp(t, db, "app_a", "a", nil)
	insertApp(t, db, "app_b", "b", nil)
	insertRole(t, db, "a1", "app_a")
	insertRole(t, db, "a2", "app_a")
	insertRole(t, db, "b1", "app_b")
	if err := roleRepository.SetDefault(ctx, "app_a", "a1"); err != nil {
		t.Fatalf("SetDefault() error = %v", err)
	}
	if err := roleRepository.SoftDelete(ctx, "a2"); err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}

	for _, id := range []string{"a2", "b1", "missing"} {
		err := roleRepository.SetDefault(ctx, "app_a", id)
		appError, ok := err.(pkgErr.Error)
		if !ok || appError.Status() != http.StatusNotFound {
			t.Errorf("SetDefault(%s): got %v, want 404", id, err)
		}
		assertDefaults(t, db, "a1")
	}
}

func TestSetDefaultConcurrent(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	roleRepository := NewRepository(db)

	insertApp(t, db, "app_a", "a", nil)
	ids := []string{"a1", "a2", "a3", "a4"}
	for _, id := range ids {
		insertRole(t, db, id, "app_a")
	}

	const rounds = 10
	errs := make(chan error, rounds*len(ids))
	start := make(chan struct{})
	var group sync.WaitGroup
	for _, id := range ids {
		group.Go(func() {
			<-start
			for range rounds {
				errs <- roleRepository.SetDefault(ctx, "app_a", id)
			}
		})
	}
	close(start)
	group.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("concurrent SetDefault() error = %v", err)
		}
	}

	count, err := db.NewSelect().TableExpr("roles").Where("is_default").Count(ctx)
	if err != nil {
		t.Fatalf("count defaults: %v", err)
	}
	if count != 1 {
		t.Errorf("expected exactly one default, got %d", count)
	}
}
