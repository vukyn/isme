import { APP_SERVICE_STATUS } from "@/consts";
import type { AppService, InvitationRoleAssignment, PermissionItem, RoleListItem } from "@/types";

/** Handing a role to every new user is both a role edit and a grant. */
const DEFAULT_ROLE_PERMISSIONS = ["role:update", "role:assign"] as const;

/** Why the default mark of a role cannot be changed from this session. */
export type DefaultRoleBlock =
	| { reason: "system_app" }
	| { reason: "admin_role" }
	| { reason: "missing_permission"; missing: string[] };

/**
 * Null when the user may set or clear the default mark of the role. A role that
 * can never be a default wins over missing permissions. The backend enforces
 * the same rules.
 */
export const getDefaultRoleBlock = (
	role: Pick<RoleListItem, "app_code" | "code">,
	can: (permission: string) => boolean
): DefaultRoleBlock | null => {
	if (role.app_code === "isme") return { reason: "system_app" };
	if (role.code === "admin") return { reason: "admin_role" };
	const missing = DEFAULT_ROLE_PERMISSIONS.filter((permission) => !can(permission));
	return missing.length > 0 ? { reason: "missing_permission", missing } : null;
};

export interface InviteDefaultRole {
	appCode: string;
	roleCode: string;
}

/**
 * Default roles an invitee receives on top of the explicit assignments: the
 * default of every active app that has no complete explicit row. A row still
 * missing its role does not override the default.
 */
export const getInviteDefaultRoles = (
	roles: RoleListItem[],
	apps: AppService[],
	assignments: InvitationRoleAssignment[]
): InviteDefaultRole[] => {
	const explicitAppIds = new Set(
		assignments.filter((assignment) => assignment.app_service_id && assignment.role_id).map((assignment) => assignment.app_service_id)
	);
	const defaults: InviteDefaultRole[] = [];
	for (const app of apps) {
		if (app.status !== APP_SERVICE_STATUS.ACTIVE || explicitAppIds.has(app.id)) continue;
		const defaultRole = roles.find((role) => role.is_default && role.app_id === app.id);
		if (defaultRole) defaults.push({ appCode: app.app_code, roleCode: defaultRole.code });
	}
	return defaults;
};

/**
 * Resolves the saved permission ids of a role to catalog items. The catalog is
 * the fresher source; the role detail covers ids the catalog was loaded without.
 */
export const resolveSavedPermissions = (
	savedIds: ReadonlySet<number>,
	catalog: PermissionItem[],
	detailPermissions: PermissionItem[]
): PermissionItem[] => {
	const byId = new Map([...detailPermissions, ...catalog].map((permission) => [permission.id, permission]));
	return [...savedIds].flatMap((id) => byId.get(id) ?? []);
};

export interface PermissionGroup {
	resource: string;
	actions: string[];
}

/** One entry per resource, sorted by resource; actions keep catalog (id) order. */
export const groupPermissionsByResource = (permissions: PermissionItem[]): PermissionGroup[] => {
	const byResource = new Map<string, string[]>();
	for (const permission of [...permissions].sort((a, b) => a.id - b.id)) {
		byResource.set(permission.resource, [...(byResource.get(permission.resource) ?? []), permission.action]);
	}
	return [...byResource.entries()]
		.sort(([a], [b]) => a.localeCompare(b))
		.map(([resource, actions]) => ({ resource, actions }));
};
