package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	iapp "github.com/vukyn/isme/internal/app"
	"github.com/vukyn/isme/internal/config"
	"github.com/vukyn/isme/internal/constants"
	appServiceRepo "github.com/vukyn/isme/internal/domains/app_service/repository"
	authModels "github.com/vukyn/isme/internal/domains/auth/models"
	authUsecase "github.com/vukyn/isme/internal/domains/auth/usecase"
	roleConstants "github.com/vukyn/isme/internal/domains/role/constants"
	roleRepo "github.com/vukyn/isme/internal/domains/role/repository"
	roleUsecase "github.com/vukyn/isme/internal/domains/role/usecase"
	userRepo "github.com/vukyn/isme/internal/domains/user/repository"
	"github.com/vukyn/isme/internal/middlewares"
	"github.com/vukyn/isme/internal/testdb"

	pkgClaims "github.com/vukyn/kuery/claims"

	"github.com/gofiber/fiber/v3"
	"github.com/sarulabs/di/v2"
)

const actingUserID = "usr_acting"

// permissionTokenAuth accepts any token and reads it as the comma-separated isme
// permissions of the caller.
type permissionTokenAuth struct {
	authUsecase.IUseCase
}

func (permissionTokenAuth) VerifyToken(ctx context.Context, req authModels.VerifyTokenRequest) (authModels.VerifyTokenResponse, error) {
	claims := pkgClaims.NewClaims(actingUserID, "acting@example.com", 3600).
		WithResourceAccess(map[string][]string{roleConstants.APP_CODE_ISME: strings.Split(req.Token, ",")})
	return authModels.VerifyTokenResponse{Ok: true, Claims: claims}, nil
}

// TestDefaultRoleRoutes drives the real routes, guards and handlers against a
// real database.
func TestDefaultRoleRoutes(t *testing.T) {
	db := testdb.Open(t)
	if _, err := db.Exec(`INSERT INTO app_services (id, app_code, app_name, app_secret, redirect_url, ctx_info, status)
		VALUES ('app_a', 'a', 'A', '', '', 'authen', 1)`); err != nil {
		t.Fatalf("insert app: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO roles (id, app_id, code, name) VALUES ('a-member', 'app_a', 'member', 'Member')`); err != nil {
		t.Fatalf("insert role: %v", err)
	}

	builder, err := di.NewBuilder()
	if err != nil {
		t.Fatalf("di builder: %v", err)
	}
	if err := builder.Add(
		di.Def{
			Name:  constants.CONTAINER_NAME_MIDDLEWARE,
			Scope: di.App,
			Build: func(di.Container) (any, error) {
				return middlewares.NewMiddleware(&config.Config{}, permissionTokenAuth{}), nil
			},
		},
		di.Def{
			Name:  constants.CONTAINER_NAME_ROLE_USECASE,
			Scope: di.Request,
			Build: func(di.Container) (any, error) {
				return roleUsecase.NewUsecase(roleRepo.NewRepository(db), userRepo.NewRepository(db), appServiceRepo.NewRepository(db)), nil
			},
		},
	); err != nil {
		t.Fatalf("add definitions: %v", err)
	}
	container := builder.Build()
	previousApp := iapp.App
	iapp.App = container
	t.Cleanup(func() {
		iapp.App = previousApp
		_ = container.DeleteWithSubContainers()
	})

	app := fiber.New()
	app.Use(middlewares.DiContainerMiddleware(container))
	SetupRoleRoutes(app.Group("/api/v1"))

	both := "role:update,role:assign"
	steps := []struct {
		name        string
		method      string
		permissions string
		wantStatus  int
		wantDefault bool
	}{
		{"set without a token", http.MethodPut, "", http.StatusUnauthorized, false},
		{"set with role:update only", http.MethodPut, "role:update", http.StatusForbidden, false},
		{"set with role:assign only", http.MethodPut, "role:assign", http.StatusForbidden, false},
		{"set with both", http.MethodPut, both, http.StatusOK, true},
		{"clear without a token", http.MethodDelete, "", http.StatusUnauthorized, true},
		{"clear with role:update only", http.MethodDelete, "role:update", http.StatusForbidden, true},
		{"clear with role:assign only", http.MethodDelete, "role:assign", http.StatusForbidden, true},
		{"clear with both", http.MethodDelete, both, http.StatusOK, false},
	}
	for _, step := range steps {
		request := httptest.NewRequest(step.method, "/api/v1/roles/a-member/default", nil)
		if step.permissions != "" {
			request.Header.Set("Authorization", "Bearer "+step.permissions)
		}
		response, err := app.Test(request)
		if err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != step.wantStatus {
			t.Errorf("%s: status %d, want %d", step.name, response.StatusCode, step.wantStatus)
		}

		var isDefault bool
		var updatedBy string
		if err := db.NewRaw(`SELECT is_default, COALESCE(updated_by, '') FROM roles WHERE id = 'a-member'`).
			Scan(context.Background(), &isDefault, &updatedBy); err != nil {
			t.Fatalf("%s: read role: %v", step.name, err)
		}
		if isDefault != step.wantDefault {
			t.Errorf("%s: is_default = %v, want %v", step.name, isDefault, step.wantDefault)
		}
		if step.wantStatus == http.StatusOK && updatedBy != actingUserID {
			t.Errorf("%s: updated_by = %q, want %q", step.name, updatedBy, actingUserID)
		}
	}
}
