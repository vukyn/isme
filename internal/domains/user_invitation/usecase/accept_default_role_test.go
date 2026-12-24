package usecase

import (
	"context"
	"errors"
	"maps"
	"testing"
	"time"

	roleRepo "github.com/vukyn/isme/internal/domains/role/repository"
	userRepo "github.com/vukyn/isme/internal/domains/user/repository"
	"github.com/vukyn/isme/internal/domains/user_invitation/entity"
	"github.com/vukyn/isme/internal/domains/user_invitation/models"
	invitationRepo "github.com/vukyn/isme/internal/domains/user_invitation/repository"
	"github.com/vukyn/isme/internal/testdb"

	"github.com/uptrace/bun"
	"github.com/vukyn/kuery/cryp"
)

// seedDefaultRoles creates apps covering every state a default role can be in.
// Only app_one and app_two carry a grantable default.
func seedDefaultRoles(t *testing.T, db *bun.DB) {
	t.Helper()
	statements := []string{
		`INSERT INTO app_services (id, app_code, app_name, app_secret, redirect_url, ctx_info, status, deleted_at) VALUES
			('app_one', 'one', 'One', '', '', 'authen', 1, NULL),
			('app_two', 'two', 'Two', '', '', 'authen', 1, NULL),
			('app_none', 'none', 'None', '', '', 'authen', 1, NULL),
			('app_deleted_role', 'deleted-role', 'Deleted role', '', '', 'authen', 1, NULL),
			('app_inactive', 'inactive', 'Inactive', '', '', 'authen', 2, NULL),
			('app_terminated', 'terminated', 'Terminated', '', '', 'authen', 3, NULL),
			('app_deleted', 'deleted', 'Deleted', '', '', 'authen', 1, CURRENT_TIMESTAMP)`,
		`INSERT INTO roles (id, app_id, code, name, is_default, deleted_at) VALUES
			('one-default', 'app_one', 'member', 'Member', TRUE, NULL),
			('one-editor', 'app_one', 'editor', 'Editor', FALSE, NULL),
			('two-default', 'app_two', 'member', 'Member', TRUE, NULL),
			('none-member', 'app_none', 'member', 'Member', FALSE, NULL),
			('deleted-role-default', 'app_deleted_role', 'member', 'Member', TRUE, CURRENT_TIMESTAMP),
			('inactive-default', 'app_inactive', 'member', 'Member', TRUE, NULL),
			('terminated-default', 'app_terminated', 'member', 'Member', TRUE, NULL),
			('deleted-default', 'app_deleted', 'member', 'Member', TRUE, NULL)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seed default roles: %v", err)
		}
	}
}

func seedInvitationWithRoles(t *testing.T, db *bun.DB, email string, assignments []entity.UserInvitationRole) (string, string) {
	t.Helper()
	rawToken := "raw-token-" + email
	invitationID, err := invitationRepo.NewRepository(db).Create(context.Background(), entity.UserInvitation{
		Email:     email,
		TokenHash: cryp.HashSHA256(rawToken),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}, assignments)
	if err != nil {
		t.Fatalf("seed invitation: %v", err)
	}
	return invitationID, rawToken
}

// readMemberships returns the app scope of every role the user holds.
func readMemberships(t *testing.T, db *bun.DB, email string) map[string]string {
	t.Helper()
	rows := []struct {
		RoleID       string `bun:"role_id"`
		AppServiceID string `bun:"app_service_id"`
	}{}
	err := db.NewSelect().TableExpr("user_roles AS ur").
		ColumnExpr("ur.role_id, COALESCE(ur.app_service_id, '') AS app_service_id").
		Join("JOIN users AS usr ON usr.id = ur.user_id").
		Where("usr.email = ?", email).
		Scan(context.Background(), &rows)
	if err != nil {
		t.Fatalf("read memberships: %v", err)
	}
	memberships := map[string]string{}
	for _, row := range rows {
		memberships[row.RoleID] = row.AppServiceID
	}
	return memberships
}

func TestAcceptGrantsDefaultRoles(t *testing.T) {
	cases := []struct {
		name        string
		assignments []entity.UserInvitationRole
		want        map[string]string
	}{
		{
			name:        "no explicit role in any app with a default",
			assignments: []entity.UserInvitationRole{{RoleID: "rol_member", AppServiceID: "app_isme"}},
			want:        map[string]string{"rol_member": "app_isme", "one-default": "app_one", "two-default": "app_two"},
		},
		{
			name:        "an explicit role replaces that app's default only",
			assignments: []entity.UserInvitationRole{{RoleID: "one-editor", AppServiceID: "app_one"}},
			want:        map[string]string{"one-editor": "app_one", "two-default": "app_two"},
		},
		{
			name:        "the default role itself given explicitly",
			assignments: []entity.UserInvitationRole{{RoleID: "one-default", AppServiceID: "app_one"}},
			want:        map[string]string{"one-default": "app_one", "two-default": "app_two"},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			db := testdb.Open(t)
			seedDefaultRoles(t, db)
			email := "defaults@example.com"
			_, rawToken := seedInvitationWithRoles(t, db, email, testCase.assignments)

			accept := newRealAcceptUsecase(db, userRepo.NewRepository(db), roleRepo.NewRepository(db))
			if err := accept.Accept(context.Background(), models.AcceptRequest{Token: rawToken, Name: "New", Password: fixturePassword}); err != nil {
				t.Fatalf("Accept() error = %v", err)
			}
			if got := readMemberships(t, db, email); !maps.Equal(got, testCase.want) {
				t.Errorf("memberships: got %v, want %v", got, testCase.want)
			}
		})
	}
}

// failOnRoleRepository fails the grant of one role after the earlier ones ran.
type failOnRoleRepository struct {
	roleRepo.IRepository
	roleID string
}

func (f *failOnRoleRepository) AddMembers(ctx context.Context, roleID string, userIDs []string, appServiceID *string) error {
	if roleID == f.roleID {
		return errInjected
	}
	return f.IRepository.AddMembers(ctx, roleID, userIDs, appServiceID)
}

func TestAcceptRollsBackWhenDefaultGrantFails(t *testing.T) {
	db := testdb.Open(t)
	seedDefaultRoles(t, db)
	email := "defaults@example.com"
	invitationID, rawToken := seedInvitationWithRoles(t, db, email,
		[]entity.UserInvitationRole{{RoleID: "rol_member", AppServiceID: "app_isme"}})

	// app_one's default is really written before app_two's fails
	accept := newRealAcceptUsecase(db, userRepo.NewRepository(db),
		&failOnRoleRepository{IRepository: roleRepo.NewRepository(db), roleID: "two-default"})
	err := accept.Accept(context.Background(), models.AcceptRequest{Token: rawToken, Name: "New", Password: fixturePassword})
	if !errors.Is(err, errInjected) {
		t.Fatalf("expected injected failure, got %v", err)
	}

	if count := countUsersByEmail(t, db, email); count != 0 {
		t.Errorf("expected no user after rollback, got %d", count)
	}
	memberships, err := db.NewSelect().TableExpr("user_roles").Count(context.Background())
	if err != nil {
		t.Fatalf("count user_roles: %v", err)
	}
	if memberships != 0 {
		t.Errorf("expected no user_roles after rollback, got %d", memberships)
	}
	assertInvitationPending(t, db, invitationID)
}
