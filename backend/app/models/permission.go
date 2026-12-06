package models

import "slices"

/**
 * UserRole enumerates supported workspace authorization roles.
 */
type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleManager UserRole = "manager"
	RoleEditor  UserRole = "editor"
	RoleViewer  UserRole = "viewer"
)

/**
 * Permission identifies a granular capability in <resource>:<action> format.
 */
type Permission string

const (
	PermissionCompanyCreate Permission = "company:create"
	PermissionCompanyRead   Permission = "company:read"
	PermissionCompanyUpdate Permission = "company:update"
	PermissionCompanyDelete Permission = "company:delete"

	PermissionTeamCreate Permission = "team:create"
	PermissionTeamRead   Permission = "team:read"
	PermissionTeamUpdate Permission = "team:update"
	PermissionTeamDelete Permission = "team:delete"

	PermissionRoleCreate Permission = "role:create"
	PermissionRoleRead   Permission = "role:read"
	PermissionRoleUpdate Permission = "role:update"
	PermissionRoleDelete Permission = "role:delete"

	PermissionResponsibilityCreate Permission = "responsibility:create"
	PermissionResponsibilityRead   Permission = "responsibility:read"
	PermissionResponsibilityDelete Permission = "responsibility:delete"

	PermissionEmployeeCreate Permission = "employee:create"
	PermissionEmployeeRead   Permission = "employee:read"
	PermissionEmployeeUpdate Permission = "employee:update"
	PermissionEmployeeDelete Permission = "employee:delete"
)

/**
 * PermissionsByRole is the single authoritative mapping from each role to its
 * granted granular permissions (PBAC / RBAC).
 */
var PermissionsByRole = map[UserRole][]Permission{
	RoleAdmin: {
		PermissionCompanyCreate, PermissionCompanyRead, PermissionCompanyUpdate, PermissionCompanyDelete,
		PermissionTeamCreate, PermissionTeamRead, PermissionTeamUpdate, PermissionTeamDelete,
		PermissionRoleCreate, PermissionRoleRead, PermissionRoleUpdate, PermissionRoleDelete,
		PermissionResponsibilityCreate, PermissionResponsibilityRead, PermissionResponsibilityDelete,
		PermissionEmployeeCreate, PermissionEmployeeRead, PermissionEmployeeUpdate, PermissionEmployeeDelete,
	},
	RoleManager: {
		PermissionCompanyCreate, PermissionCompanyRead, PermissionCompanyUpdate,
		PermissionTeamCreate, PermissionTeamRead, PermissionTeamUpdate, PermissionTeamDelete,
		PermissionRoleCreate, PermissionRoleRead, PermissionRoleUpdate, PermissionRoleDelete,
		PermissionResponsibilityCreate, PermissionResponsibilityRead, PermissionResponsibilityDelete,
		PermissionEmployeeCreate, PermissionEmployeeRead, PermissionEmployeeUpdate, PermissionEmployeeDelete,
	},
	RoleEditor: {
		PermissionCompanyRead,
		PermissionTeamRead,
		PermissionRoleRead,
		PermissionResponsibilityCreate, PermissionResponsibilityRead,
		PermissionEmployeeCreate, PermissionEmployeeRead, PermissionEmployeeUpdate,
	},
	RoleViewer: {
		PermissionCompanyRead,
		PermissionTeamRead,
		PermissionRoleRead,
		PermissionResponsibilityRead,
		PermissionEmployeeRead,
	},
}

/**
 * HasPermission returns true when the given role grants the requested granular
 * permission, defaulting to deny for unknown or empty roles.
 */
func HasPermission(role UserRole, requiredPermission Permission) bool {
	grantedPermissions, exists := PermissionsByRole[role]
	if !exists {
		return false
	}

	return slices.Contains(grantedPermissions, requiredPermission)
}

/**
 * PermissionsForRole returns a defensive copy of all permissions granted to
 * the specified role, or an empty slice when the role is unknown.
 */
func PermissionsForRole(role UserRole) []Permission {
	grantedPermissions, exists := PermissionsByRole[role]
	if !exists {
		return []Permission{}
	}

	copiedPermissions := make([]Permission, len(grantedPermissions))
	copy(copiedPermissions, grantedPermissions)

	return copiedPermissions
}
