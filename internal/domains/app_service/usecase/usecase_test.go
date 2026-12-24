package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/vukyn/isme/internal/config"
	"github.com/vukyn/isme/internal/domains/app_service/constants"
	"github.com/vukyn/isme/internal/domains/app_service/entity"
	"github.com/vukyn/isme/internal/domains/app_service/models"
	appServiceRepo "github.com/vukyn/isme/internal/domains/app_service/repository"
	roleModels "github.com/vukyn/isme/internal/domains/role/models"
	roleUsecase "github.com/vukyn/isme/internal/domains/role/usecase"
	userEntity "github.com/vukyn/isme/internal/domains/user/entity"
	userModels "github.com/vukyn/isme/internal/domains/user/models"
	userRepo "github.com/vukyn/isme/internal/domains/user/repository"

	"github.com/vukyn/kuery/cryp/aes"
	pkgCtx "github.com/vukyn/kuery/ctxv3"
)

const testAESSecret = "test-aes-secret"

// === Fakes ===

type fakeAppServiceRepository struct {
	appServicesByID   map[string]entity.AppService
	appServicesByCode map[string]entity.AppService
	listResult        []entity.AppService
	listTotal         int64
	listRequests      []models.ListRequest
	updatedStatuses   map[string]int32
	updatedSecrets    map[string]string
	updateRequests    []entity.UpdateRequest
}

var _ appServiceRepo.IRepository = (*fakeAppServiceRepository)(nil)

func newFakeAppServiceRepository() *fakeAppServiceRepository {
	return &fakeAppServiceRepository{
		appServicesByID:   map[string]entity.AppService{},
		appServicesByCode: map[string]entity.AppService{},
		updatedStatuses:   map[string]int32{},
		updatedSecrets:    map[string]string{},
	}
}

func (f *fakeAppServiceRepository) Create(ctx context.Context, req entity.CreateRequest) (string, error) {
	return "", nil
}

func (f *fakeAppServiceRepository) GetByID(ctx context.Context, id string) (entity.AppService, error) {
	return f.appServicesByID[id], nil
}

func (f *fakeAppServiceRepository) GetByIDs(ctx context.Context, ids []string) (map[string]entity.AppService, error) {
	result := map[string]entity.AppService{}
	for _, id := range ids {
		if app, ok := f.appServicesByID[id]; ok {
			result[id] = app
		}
	}
	return result, nil
}

func (f *fakeAppServiceRepository) GetByCode(ctx context.Context, code string) (entity.AppService, error) {
	return f.appServicesByCode[code], nil
}

func (f *fakeAppServiceRepository) Update(ctx context.Context, req entity.UpdateRequest) error {
	f.updateRequests = append(f.updateRequests, req)
	if req.AppSecret != nil {
		f.updatedSecrets[req.ID] = *req.AppSecret
	}
	return nil
}

func (f *fakeAppServiceRepository) List(ctx context.Context, req models.ListRequest) ([]entity.AppService, int64, error) {
	f.listRequests = append(f.listRequests, req)
	return f.listResult, f.listTotal, nil
}

func (f *fakeAppServiceRepository) UpdateStatus(ctx context.Context, id string, status int32) error {
	f.updatedStatuses[id] = status
	return nil
}

type fakeUserRepository struct{}

var _ userRepo.IRepository = (*fakeUserRepository)(nil)

func (f *fakeUserRepository) Create(ctx context.Context, req userModels.CreateRequest) (string, error) {
	return "", nil
}

func (f *fakeUserRepository) GetByID(ctx context.Context, id string) (userEntity.User, error) {
	return userEntity.User{}, nil
}

func (f *fakeUserRepository) GetByEmail(ctx context.Context, email string) (userEntity.User, error) {
	return userEntity.User{}, nil
}

func (f *fakeUserRepository) SetPassword(ctx context.Context, id string, password string) error {
	return nil
}

func (f *fakeUserRepository) UpdateProfile(ctx context.Context, id string, name string, avatarURL string) error {
	return nil
}

func (f *fakeUserRepository) UpdateLastLogin(ctx context.Context, id string) error {
	return nil
}

func (f *fakeUserRepository) Verify(ctx context.Context, id string) error {
	return nil
}

func (f *fakeUserRepository) List(ctx context.Context, req userModels.ListRequest) ([]userEntity.User, int64, error) {
	return nil, 0, nil
}

func (f *fakeUserRepository) UpdateStatus(ctx context.Context, id string, status int32) error {
	return nil
}

func (f *fakeUserRepository) SoftDelete(ctx context.Context, id string) error {
	return nil
}

// === Helpers ===

type fakeRoleUsecase struct {
	provisionedAppIDs []string
}

var _ roleUsecase.IUseCase = (*fakeRoleUsecase)(nil)

func (f *fakeRoleUsecase) List(ctx context.Context, req roleModels.ListRequest) ([]roleModels.RoleListItem, error) {
	return nil, nil
}

func (f *fakeRoleUsecase) Create(ctx context.Context, req roleModels.CreateRequest) (roleModels.CreateResponse, error) {
	return roleModels.CreateResponse{}, nil
}

func (f *fakeRoleUsecase) GetDetail(ctx context.Context, id string) (roleModels.RoleDetailResponse, error) {
	return roleModels.RoleDetailResponse{}, nil
}

func (f *fakeRoleUsecase) Update(ctx context.Context, id string, req roleModels.UpdateRequest) error {
	return nil
}

func (f *fakeRoleUsecase) Delete(ctx context.Context, id string) error {
	return nil
}

func (f *fakeRoleUsecase) SetPermissions(ctx context.Context, id string, req roleModels.SetPermissionsRequest) error {
	return nil
}

func (f *fakeRoleUsecase) ListPermissions(ctx context.Context, req roleModels.ListPermissionsRequest) ([]roleModels.PermissionItem, error) {
	return nil, nil
}

func (f *fakeRoleUsecase) CreatePermissions(ctx context.Context, req roleModels.CreatePermissionsRequest) ([]roleModels.PermissionItem, error) {
	return nil, nil
}

func (f *fakeRoleUsecase) DeletePermission(ctx context.Context, permissionID int64) error {
	return nil
}

func (f *fakeRoleUsecase) UpdatePermissionAppearance(ctx context.Context, req roleModels.UpdatePermissionAppearanceRequest) error {
	return nil
}

func (f *fakeRoleUsecase) ProvisionDefaultRoles(ctx context.Context, appID string) error {
	f.provisionedAppIDs = append(f.provisionedAppIDs, appID)
	return nil
}

func (f *fakeRoleUsecase) ListMembers(ctx context.Context, id string, req roleModels.ListMembersRequest) (roleModels.ListMembersResponse, error) {
	return roleModels.ListMembersResponse{}, nil
}

func (f *fakeRoleUsecase) SetDefault(ctx context.Context, id string) error {
	return nil
}

func (f *fakeRoleUsecase) ClearDefault(ctx context.Context, id string) error {
	return nil
}

func (f *fakeRoleUsecase) AddMembers(ctx context.Context, id string, req roleModels.AddMembersRequest) error {
	return nil
}

func (f *fakeRoleUsecase) RemoveMember(ctx context.Context, id string, userID string, appServiceID *string) error {
	return nil
}

func newTestUsecase(fakeAppService *fakeAppServiceRepository) IUseCase {
	cfg := &config.Config{}
	cfg.AES.Secret = testAESSecret
	return NewUsecase(fakeAppService, &fakeUserRepository{}, &fakeRoleUsecase{}, cfg)
}

func encryptTestSecret(t *testing.T, plainSecret string, ctxInfo string) string {
	t.Helper()
	encrypted, err := aes.Encrypt(plainSecret, testAESSecret, ctxInfo)
	if err != nil {
		t.Fatalf("failed to encrypt test secret: %v", err)
	}
	return encrypted
}

// === Tests ===

func TestListApps(t *testing.T) {
	t.Run("mapping correctness", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		updatedAt := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
		fakeAppService.listResult = []entity.AppService{
			{
				ID:          "app-1",
				AppCode:     "code-1",
				AppName:     "App One",
				AppSecret:   "encrypted-secret",
				RedirectURL: "https://one.local/callback",
				CtxInfo:     constants.CtxInfoAuthen,
				Status:      constants.AppServiceStatusActive,
				CreatedAt:   createdAt,
				CreatedBy:   "user-a",
				UpdatedAt:   updatedAt,
				UpdatedBy:   "user-b",
			},
			{
				ID:      "app-2",
				AppCode: "code-2",
				AppName: "App Two",
				Status:  constants.AppServiceStatusInactive,
			},
		}
		fakeAppService.listTotal = 2
		testUsecase := newTestUsecase(fakeAppService)

		response, err := testUsecase.ListApps(context.Background(), models.ListRequest{Page: 1, PageSize: 10})
		if err != nil {
			t.Fatalf("ListApps() error = %v", err)
		}
		if response.Total != 2 {
			t.Errorf("total = %d, want 2", response.Total)
		}
		if response.Page != 1 {
			t.Errorf("page = %d, want 1", response.Page)
		}
		if len(response.Items) != 2 {
			t.Fatalf("items length = %d, want 2", len(response.Items))
		}
		first := response.Items[0]
		if first.ID != "app-1" || first.AppCode != "code-1" || first.AppName != "App One" {
			t.Errorf("unexpected first item identity: %+v", first)
		}
		if first.RedirectURL != "https://one.local/callback" || first.CtxInfo != constants.CtxInfoAuthen {
			t.Errorf("unexpected first item details: %+v", first)
		}
		if first.Status != constants.AppServiceStatusActive {
			t.Errorf("first status = %d, want %d", first.Status, constants.AppServiceStatusActive)
		}
		if first.CreatedAt != createdAt.Format(time.RFC3339) {
			t.Errorf("created_at = %q, want %q", first.CreatedAt, createdAt.Format(time.RFC3339))
		}
		if first.UpdatedAt != updatedAt.Format(time.RFC3339) {
			t.Errorf("updated_at = %q, want %q", first.UpdatedAt, updatedAt.Format(time.RFC3339))
		}
		if first.CreatedBy != "user-a" || first.UpdatedBy != "user-b" {
			t.Errorf("unexpected audit fields: %+v", first)
		}
		second := response.Items[1]
		if second.CreatedAt != "" || second.UpdatedAt != "" {
			t.Errorf("zero timestamps must map to empty strings, got created_at=%q updated_at=%q", second.CreatedAt, second.UpdatedAt)
		}
	})

	t.Run("page zero normalized to one", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		testUsecase := newTestUsecase(fakeAppService)

		response, err := testUsecase.ListApps(context.Background(), models.ListRequest{Page: 0, PageSize: 0})
		if err != nil {
			t.Fatalf("ListApps() error = %v", err)
		}
		if response.Page != 1 {
			t.Errorf("page = %d, want 1", response.Page)
		}
		if len(fakeAppService.listRequests) != 1 {
			t.Fatalf("repo List calls = %d, want 1", len(fakeAppService.listRequests))
		}
		normalized := fakeAppService.listRequests[0]
		if normalized.Page != 1 || normalized.PageSize != 10 {
			t.Errorf("repo received page=%d pageSize=%d, want 1/10", normalized.Page, normalized.PageSize)
		}
	})

	t.Run("invalid filters rejected", func(t *testing.T) {
		tests := []struct {
			name    string
			request models.ListRequest
		}{
			{"invalid status", models.ListRequest{Status: 4}},
			{"negative status", models.ListRequest{Status: -1}},
			{"invalid ctx_info", models.ListRequest{CtxInfo: "unknown"}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				fakeAppService := newFakeAppServiceRepository()
				testUsecase := newTestUsecase(fakeAppService)

				_, err := testUsecase.ListApps(context.Background(), tt.request)
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if len(fakeAppService.listRequests) != 0 {
					t.Error("repo List was called despite rejection")
				}
			})
		}
	})
}

func TestUpdateAppStatus(t *testing.T) {
	tests := []struct {
		name          string
		appServiceID  string
		currentStatus int32
		newStatus     int32
		wantErr       string
		wantUpdated   bool
	}{
		{"active to inactive", "app-1", constants.AppServiceStatusActive, constants.AppServiceStatusInactive, "", true},
		{"inactive to active", "app-1", constants.AppServiceStatusInactive, constants.AppServiceStatusActive, "", true},
		{"active to terminated", "app-1", constants.AppServiceStatusActive, constants.AppServiceStatusTerminated, "", true},
		{"inactive to terminated", "app-1", constants.AppServiceStatusInactive, constants.AppServiceStatusTerminated, "", true},
		{"terminated is terminal", "app-1", constants.AppServiceStatusTerminated, constants.AppServiceStatusActive, "app service is terminated", false},
		{"terminated to terminated rejected", "app-1", constants.AppServiceStatusTerminated, constants.AppServiceStatusTerminated, "app service is terminated", false},
		{"unknown id rejected", "app-unknown", constants.AppServiceStatusActive, constants.AppServiceStatusInactive, "app service not found", false},
		{"status zero rejected", "app-1", constants.AppServiceStatusActive, 0, "invalid status, must be 1 (active), 2 (inactive) or 3 (terminated)", false},
		{"status out of range rejected", "app-1", constants.AppServiceStatusActive, 4, "invalid status, must be 1 (active), 2 (inactive) or 3 (terminated)", false},
		{"same status no-op", "app-1", constants.AppServiceStatusActive, constants.AppServiceStatusActive, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeAppService := newFakeAppServiceRepository()
			fakeAppService.appServicesByID["app-1"] = entity.AppService{
				ID:     "app-1",
				Status: tt.currentStatus,
			}
			testUsecase := newTestUsecase(fakeAppService)

			err := testUsecase.UpdateStatus(context.Background(), tt.appServiceID, models.UpdateStatusRequest{Status: tt.newStatus})
			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if err.Error() != tt.wantErr {
					t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
				}
				if len(fakeAppService.updatedStatuses) != 0 {
					t.Error("status was updated despite rejection")
				}
				return
			}
			if err != nil {
				t.Fatalf("UpdateStatus() error = %v", err)
			}
			if tt.wantUpdated {
				if got := fakeAppService.updatedStatuses[tt.appServiceID]; got != tt.newStatus {
					t.Errorf("updated status = %d, want %d", got, tt.newStatus)
				}
				return
			}
			if len(fakeAppService.updatedStatuses) != 0 {
				t.Error("no-op update must not call the repository")
			}
		})
	}
}

func TestVerifyApp(t *testing.T) {
	tests := []struct {
		name   string
		status int32
		wantOk bool
	}{
		{"active app passes", constants.AppServiceStatusActive, true},
		{"inactive app fails", constants.AppServiceStatusInactive, false},
		{"terminated app fails", constants.AppServiceStatusTerminated, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plainSecret := "plain-secret"
			encryptedSecret := encryptTestSecret(t, plainSecret, constants.CtxInfoAuthen)

			fakeAppService := newFakeAppServiceRepository()
			fakeAppService.appServicesByCode["code-1"] = entity.AppService{
				ID:        "app-1",
				AppCode:   "code-1",
				AppSecret: encryptedSecret,
				CtxInfo:   constants.CtxInfoAuthen,
				Status:    tt.status,
			}
			testUsecase := newTestUsecase(fakeAppService)

			response, err := testUsecase.VerifyApp(context.Background(), models.VerifyRequest{
				AppCode:   "code-1",
				CtxInfo:   constants.CtxInfoAuthen,
				AppSecret: plainSecret,
			})
			if err != nil {
				t.Fatalf("VerifyApp() error = %v", err)
			}
			if response.Ok != tt.wantOk {
				t.Errorf("ok = %v, want %v", response.Ok, tt.wantOk)
			}
		})
	}
}

func TestRefreshApp(t *testing.T) {
	tests := []struct {
		name    string
		status  int32
		wantErr string
	}{
		{"active app refreshed", constants.AppServiceStatusActive, ""},
		{"terminated app rejected", constants.AppServiceStatusTerminated, "app service is terminated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encryptedSecret := encryptTestSecret(t, "plain-secret", constants.CtxInfoAuthen)

			fakeAppService := newFakeAppServiceRepository()
			fakeAppService.appServicesByCode["code-1"] = entity.AppService{
				ID:        "app-1",
				AppCode:   "code-1",
				AppSecret: encryptedSecret,
				CtxInfo:   constants.CtxInfoAuthen,
				Status:    tt.status,
				CreatedBy: "user-a",
			}
			testUsecase := newTestUsecase(fakeAppService)

			ctx := context.WithValue(context.Background(), pkgCtx.UserIDKey, "user-a")
			response, err := testUsecase.RefreshApp(ctx, models.RefreshRequest{
				AppCode:   "code-1",
				AppSecret: encryptedSecret,
				CtxInfo:   constants.CtxInfoAuthen,
			})
			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if err.Error() != tt.wantErr {
					t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
				}
				if len(fakeAppService.updatedSecrets) != 0 {
					t.Error("secret was rotated despite rejection")
				}
				return
			}
			if err != nil {
				t.Fatalf("RefreshApp() error = %v", err)
			}
			if response.AppSecret == "" {
				t.Error("expected a new app_secret, got empty string")
			}
			if _, ok := fakeAppService.updatedSecrets["app-1"]; !ok {
				t.Error("rotated secret was not persisted")
			}
		})
	}
}

func TestGetApp(t *testing.T) {
	t.Run("returns appearance fields", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		fakeAppService.appServicesByID["app-1"] = entity.AppService{
			ID:      "app-1",
			AppCode: "code-1",
			AppName: "App One",
			Status:  constants.AppServiceStatusActive,
			Icon:    "shield",
			Color:   "violet",
		}
		testUsecase := newTestUsecase(fakeAppService)

		item, err := testUsecase.GetApp(context.Background(), "app-1")
		if err != nil {
			t.Fatalf("GetApp() error = %v", err)
		}
		if item.Icon != "shield" || item.Color != "violet" {
			t.Errorf("appearance = %q/%q, want shield/violet", item.Icon, item.Color)
		}
	})

	t.Run("unknown id rejected", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		testUsecase := newTestUsecase(fakeAppService)

		_, err := testUsecase.GetApp(context.Background(), "missing")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err.Error() != "app service not found" {
			t.Errorf("error = %q, want %q", err.Error(), "app service not found")
		}
	})
}

func TestUpdateAppearance(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	t.Run("persists partial fields", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		fakeAppService.appServicesByID["app-1"] = entity.AppService{
			ID:     "app-1",
			Status: constants.AppServiceStatusTerminated, // appearance edits allowed regardless of status
		}
		testUsecase := newTestUsecase(fakeAppService)

		err := testUsecase.UpdateAppearance(context.Background(), "app-1", models.UpdateAppearanceRequest{
			Icon:  strPtr("database"),
			Color: strPtr("cyan"),
		})
		if err != nil {
			t.Fatalf("UpdateAppearance() error = %v", err)
		}
		if len(fakeAppService.updateRequests) != 1 {
			t.Fatalf("repo Update calls = %d, want 1", len(fakeAppService.updateRequests))
		}
		req := fakeAppService.updateRequests[0]
		if req.Icon == nil || *req.Icon != "database" || req.Color == nil || *req.Color != "cyan" {
			t.Errorf("unexpected update request: %+v", req)
		}
		if req.AppName != nil {
			t.Errorf("app_name should be nil, got %v", *req.AppName)
		}
	})

	t.Run("rejects unknown id", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		testUsecase := newTestUsecase(fakeAppService)

		err := testUsecase.UpdateAppearance(context.Background(), "missing", models.UpdateAppearanceRequest{
			Icon: strPtr("shield"),
		})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err.Error() != "app service not found" {
			t.Errorf("error = %q, want %q", err.Error(), "app service not found")
		}
		if len(fakeAppService.updateRequests) != 0 {
			t.Error("repo Update called despite unknown id")
		}
	})

	t.Run("validation failures", func(t *testing.T) {
		tests := []struct {
			name    string
			request models.UpdateAppearanceRequest
		}{
			{"no fields", models.UpdateAppearanceRequest{}},
			{"empty app_name", models.UpdateAppearanceRequest{AppName: strPtr("")}},
			{"invalid icon", models.UpdateAppearanceRequest{Icon: strPtr("not-an-icon")}},
			{"invalid color", models.UpdateAppearanceRequest{Color: strPtr("chartreuse")}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				fakeAppService := newFakeAppServiceRepository()
				fakeAppService.appServicesByID["app-1"] = entity.AppService{ID: "app-1"}
				testUsecase := newTestUsecase(fakeAppService)

				err := testUsecase.UpdateAppearance(context.Background(), "app-1", tt.request)
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if len(fakeAppService.updateRequests) != 0 {
					t.Error("repo Update called despite validation failure")
				}
			})
		}
	})
}

// The seeded isme self-app is read-only — the usecase must reject every mutation
// so the API/URL cannot bypass the disabled UI controls.
func TestPlatformAppReadOnly(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	t.Run("UpdateAppearance rejects the isme platform app", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		fakeAppService.appServicesByID[constants.PlatformAppID] = entity.AppService{
			ID:      constants.PlatformAppID,
			AppCode: constants.PlatformAppCode,
		}
		testUsecase := newTestUsecase(fakeAppService)

		err := testUsecase.UpdateAppearance(context.Background(), constants.PlatformAppID, models.UpdateAppearanceRequest{
			Icon: strPtr("database"),
		})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(fakeAppService.updateRequests) != 0 {
			t.Error("repo Update called for the read-only platform app")
		}
	})

	t.Run("UpdateStatus rejects the isme platform app", func(t *testing.T) {
		fakeAppService := newFakeAppServiceRepository()
		fakeAppService.appServicesByID[constants.PlatformAppID] = entity.AppService{
			ID:      constants.PlatformAppID,
			AppCode: constants.PlatformAppCode,
			Status:  constants.AppServiceStatusActive,
		}
		testUsecase := newTestUsecase(fakeAppService)

		err := testUsecase.UpdateStatus(context.Background(), constants.PlatformAppID, models.UpdateStatusRequest{
			Status: constants.AppServiceStatusInactive,
		})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(fakeAppService.updatedStatuses) != 0 {
			t.Error("repo UpdateStatus called for the read-only platform app")
		}
	})
}

func (f *fakeUserRepository) ListUnverifiedCreatedBefore(ctx context.Context, before time.Time) ([]string, error) {
	return []string{}, nil
}

func (f *fakeUserRepository) SoftDeleteByIDs(ctx context.Context, ids []string, deletedBy string) (int64, error) {
	return int64(len(ids)), nil
}
