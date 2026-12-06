/**
 * Supported workspace authorization roles synchronized with the backend PBAC model.
 */
export type UserRole = 'admin' | 'manager' | 'editor' | 'viewer'

/**
 * Granular capability identifiers following the `<resource>:<action>` format.
 */
export type Permission =
   | 'company:create'
   | 'company:read'
   | 'company:update'
   | 'company:delete'
   | 'team:create'
   | 'team:read'
   | 'team:update'
   | 'team:delete'
   | 'role:create'
   | 'role:read'
   | 'role:update'
   | 'role:delete'
   | 'responsibility:create'
   | 'responsibility:read'
   | 'responsibility:delete'
   | 'employee:create'
   | 'employee:read'
   | 'employee:update'
   | 'employee:delete'

/**
 * Central source of truth mapping each role to its granted permissions.
 */
export const permissionsByRole: Record<UserRole, readonly Permission[]> = {
   admin: [
      'company:create', 'company:read', 'company:update', 'company:delete',
      'team:create', 'team:read', 'team:update', 'team:delete',
      'role:create', 'role:read', 'role:update', 'role:delete',
      'responsibility:create', 'responsibility:read', 'responsibility:delete',
      'employee:create', 'employee:read', 'employee:update', 'employee:delete',
   ],
   manager: [
      'company:create', 'company:read', 'company:update',
      'team:create', 'team:read', 'team:update', 'team:delete',
      'role:create', 'role:read', 'role:update', 'role:delete',
      'responsibility:create', 'responsibility:read', 'responsibility:delete',
      'employee:create', 'employee:read', 'employee:update', 'employee:delete',
   ],
   editor: [
      'company:read',
      'team:read',
      'role:read',
      'responsibility:create', 'responsibility:read',
      'employee:create', 'employee:read', 'employee:update',
   ],
   viewer: [
      'company:read',
      'team:read',
      'role:read',
      'responsibility:read',
      'employee:read',
   ],
}

/**
 * Checks whether the given user role grants the requested granular permission,
 * defaulting to deny when the role is missing or unknown.
 */
export function hasPermission(role: UserRole | undefined, permission: Permission): boolean {
   if (!role) {
      return false
   }

   return permissionsByRole[role]?.includes(permission) ?? false
}
