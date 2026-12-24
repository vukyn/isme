package usecase

import (
	"context"
	"net/http"
	"testing"

	appServiceRepo "github.com/vukyn/isme/internal/domains/app_service/repository"
	roleConstants "github.com/vukyn/isme/internal/domains/role/constants"
	"github.com/vukyn/isme/internal/domains/role/models"
	roleRepo "github.com/vukyn/isme/internal/domains/role/repository"
	userRepo "github.com/vukyn/isme/internal/domains/user/repository"
	"github.com/vukyn/isme/internal/testdb"

	pkgErr "github.com/vukyn/kuery/http/errors"

	"github.com/uptrace/bun"
)

func newRealRoleUsecase(db *bun.DB) IUseCase {
	return NewUsecase(roleRepo.NewRepository(db), userRepo.NewRepository(db), appServiceRepo.NewRepository(db))
}

func assertStatus(t *testing.T, err error, want int) {
	t.Helper()
	appError, ok := err.(pkgErr.Error)
	if !ok || appError.Status() != want {
		t.Errorf("got error %v, want status %d", err, want)
	}
}

func TestSetDefaultGuards(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	roleUsecase := newRealRoleUsecase(db)

	if _, err := db.Exec(`INSERT INTO app_services (id, app_code, app_name, app_secret, redirect_url, ctx_info, status)
		VALUES ('app_a', 'a', 'A', '', '', 'authen', 1)`); err != nil {
		t.Fatalf("insert app: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO roles (id, app_id, code, name) VALUES
		('a-admin', 'app_a', 'admin', 'Admin'),
		('a-member', 'app_a', 'member', 'Member'),
		('a-orphan', 'app_gone', 'member', 'Member'),
		('isme-custom', ?, 'custom', 'Custom')`, roleConstants.APP_ID_ISME); err != nil {
		t.Fatalf("insert roles: %v", err)
	}

	cases := []struct {
		name   string
		roleID string
		want   int
	}{
		{"isme system role", roleConstants.ROLE_ID_MEMBER, http.StatusForbidden},
		{"isme custom role", "isme-custom", http.StatusForbidden},
		{"admin role of another app", "a-admin", http.StatusForbidden},
		{"unknown role", "missing", http.StatusNotFound},
		{"role of a missing app", "a-orphan", http.StatusBadRequest},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertStatus(t, roleUsecase.SetDefault(ctx, testCase.roleID), testCase.want)
		})
	}

	// an edit cannot turn a role into, or out of, a guarded one
	if err := roleUsecase.Update(ctx, "a-admin", models.UpdateRequest{Name: "Member"}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	assertStatus(t, roleUsecase.SetDefault(ctx, "a-admin"), http.StatusForbidden)

	count, err := db.NewSelect().TableExpr("roles").Where("is_default").Count(ctx)
	if err != nil {
		t.Fatalf("count defaults: %v", err)
	}
	if count != 0 {
		t.Fatalf("a rejected call must mark nothing, got %d defaults", count)
	}
}

func TestDefaultRoleInDetail(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	roleUsecase := newRealRoleUsecase(db)

	if _, err := db.Exec(`INSERT INTO app_services (id, app_code, app_name, app_secret, redirect_url, ctx_info, status)
		VALUES ('app_a', 'a', 'A', '', '', 'authen', 1)`); err != nil {
		t.Fatalf("insert app: %v", err)
	}
	created, err := roleUsecase.Create(ctx, models.CreateRequest{AppID: "app_a", Code: "member", Name: "Member"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	assertDetail := func(want bool) {
		t.Helper()
		detail, err := roleUsecase.GetDetail(ctx, created.ID)
		if err != nil {
			t.Fatalf("GetDetail() error = %v", err)
		}
		if detail.IsDefault != want {
			t.Errorf("is_default = %v, want %v", detail.IsDefault, want)
		}
	}

	assertDetail(false)
	if err := roleUsecase.SetDefault(ctx, created.ID); err != nil {
		t.Fatalf("SetDefault() error = %v", err)
	}
	assertDetail(true)
	// an ordinary edit keeps the mark
	if err := roleUsecase.Update(ctx, created.ID, models.UpdateRequest{Name: "Renamed"}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	assertDetail(true)
	if err := roleUsecase.ClearDefault(ctx, created.ID); err != nil {
		t.Fatalf("ClearDefault() error = %v", err)
	}
	assertDetail(false)
	assertStatus(t, roleUsecase.ClearDefault(ctx, "missing"), http.StatusNotFound)
}
