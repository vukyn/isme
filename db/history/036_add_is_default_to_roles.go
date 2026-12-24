package history

import (
	"context"

	"github.com/uptrace/bun"

	pkgMigrate "github.com/vukyn/kuery/bun/migrate"
)

// m036AddIsDefaultToRoles lets an app mark one live role as the role every new
// user receives. No role is marked here: an admin has to opt in.
var m036AddIsDefaultToRoles = pkgMigrate.Migration{
	Name: "036_add_is_default_to_roles",
	Up: func(db bun.IDB) error {
		ctx := context.Background()
		if _, err := db.ExecContext(ctx,
			`ALTER TABLE roles ADD COLUMN IF NOT EXISTS is_default BOOLEAN NOT NULL DEFAULT FALSE`); err != nil {
			return err
		}
		_, err := db.ExecContext(ctx,
			`CREATE UNIQUE INDEX IF NOT EXISTS roles_app_default_live_uidx ON roles (app_id) WHERE is_default AND deleted_at IS NULL`)
		return err
	},
	Down: func(db bun.IDB) error {
		ctx := context.Background()
		if _, err := db.ExecContext(ctx, `DROP INDEX IF EXISTS roles_app_default_live_uidx`); err != nil {
			return err
		}
		_, err := db.ExecContext(ctx, `ALTER TABLE roles DROP COLUMN IF EXISTS is_default`)
		return err
	},
}
