package auth

// Roles is every role one person holds: the main role first, then any extra roles ("User"."extraRoles").
// A person holds the union of the permissions of all their roles, so in a small office one person can be the
// Finance, Sales and Production manager at once.
type Roles []Role

// RolesOf builds the role set of a user from the main role and the extra roles (duplicates and the main role
// repeated among the extras are dropped; unknown names are ignored).
func RolesOf(main Role, extra ...string) Roles {
	rs := Roles{main}
	for _, x := range extra {
		r := Role(x)
		if r.Valid() && !rs.Has(r) {
			rs = append(rs, r)
		}
	}
	return rs
}

// Main is the main role ("" for an empty set).
func (rs Roles) Main() Role {
	if len(rs) == 0 {
		return ""
	}
	return rs[0]
}

// Extra is the roles after the main one.
func (rs Roles) Extra() Roles {
	if len(rs) < 2 {
		return Roles{}
	}
	return rs[1:]
}

// Has reports whether r is one of the roles.
func (rs Roles) Has(r Role) bool {
	for _, x := range rs {
		if x == r {
			return true
		}
	}
	return false
}

// HasAny reports whether any of rs is in want.
func (rs Roles) HasAny(want ...Role) bool {
	for _, r := range want {
		if rs.Has(r) {
			return true
		}
	}
	return false
}

// IsSuperAdmin is true when the set holds SUPER_ADMIN.
func (rs Roles) IsSuperAdmin() bool { return rs.Has(RoleSuperAdmin) }

// Can reports whether any of the roles holds p.
func (rs Roles) Can(p Permission) bool {
	for _, r := range rs {
		if Can(r, p) {
			return true
		}
	}
	return false
}

// Permissions lists the union of the roles' permissions (matrix order).
func (rs Roles) Permissions() []string {
	out := make([]string, 0, len(Matrix))
	for _, m := range Matrix {
		if rs.Can(m.P) {
			out = append(out, string(m.P))
		}
	}
	return out
}

// Strings returns the role names.
func (rs Roles) Strings() []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = string(r)
	}
	return out
}

// PlantScoped reports whether a person with these roles is pinned to plantID: only when EVERY role is pinned
// (a site role, or a Stock Officer with a plant). Site roles only combine with other site roles (see CheckCombination),
// so a mixed set never quietly widens a site role to every plant.
func (rs Roles) PlantScoped(plantID string) bool {
	if len(rs) == 0 {
		return false
	}
	for _, r := range rs {
		if !UserPlantScoped(r, plantID) {
			return false
		}
	}
	return true
}

// NeedsPlant is true when one of the roles must have a plant (Supervisor, Lead Operator, Operator).
func (rs Roles) NeedsPlant() bool {
	for _, r := range rs {
		if IsPlantScoped(r) {
			return true
		}
	}
	return false
}

// Combination problems returned by CheckCombination (also i18n keys under "users.").
const (
	ComboSuperAlone = "roles_super_alone" // the Super Administrator holds everything and takes no extra role
	ComboSiteMix    = "roles_site_mix"    // a site role only combines with other site roles or the Stock Officer
)

// CheckCombination validates main + extra roles; it returns "" when the combination is allowed.
func CheckCombination(rs Roles) string {
	if len(rs) < 2 {
		return ""
	}
	if rs.IsSuperAdmin() {
		return ComboSuperAlone
	}
	if rs.NeedsPlant() {
		for _, r := range rs {
			if !IsPlantScoped(r) && !IsOptionallyPlantScoped(r) {
				return ComboSiteMix
			}
		}
	}
	return ""
}

// All is the user's full role set (main role first). A User built in code with only Role set has just that role.
func (u *User) All() Roles {
	if len(u.Roles) == 0 || u.Roles[0] != u.Role {
		return Roles{u.Role}
	}
	return u.Roles
}

// Has reports whether the user holds role r (main or extra).
func (u *User) Has(r Role) bool { return u.All().Has(r) }
