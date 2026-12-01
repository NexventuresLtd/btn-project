/** Site scoping, mirroring backend auth.UserPlantScoped (docs/ARCHITECTURE.md "Roles & access"). */

/** Roles that must have a site and only ever see that site. */
export const PLANT_SCOPED_ROLES = ["SUPERVISOR", "LEAD_OPERATOR", "OPERATOR"];
/** Roles that are pinned to a location only when one is assigned (otherwise they work across all locations). */
export const OPTIONALLY_SCOPED_ROLES = ["STOCK_OFFICER"];

/** Every role a user holds: the main role first, then the extra roles. */
export function userRoles(user: { role: string; roles?: string[] | null }): string[] {
  return user.roles?.length && user.roles[0] === user.role ? user.roles : [user.role];
}

/**
 * The plant a signed-in user is pinned to, or null when they may choose any plant. Someone holding several roles is
 * pinned only when every role is a site role (mirrors backend auth.Roles.PlantScoped).
 */
export function pinnedPlantId(user: { role: string; roles?: string[] | null; plant?: { id: string } | null } | null | undefined): string | null {
  if (!user?.plant) return null;
  const pinned = userRoles(user).every((r) => PLANT_SCOPED_ROLES.includes(r) || OPTIONALLY_SCOPED_ROLES.includes(r));
  return pinned ? user.plant.id : null;
}
