// Package perm lists the permissions an API route can require.
package perm

// Perm is the permission a route needs. The zero value means "not set", and
// a route without a permission is denied.
type Perm uint8

const (
	// Public routes are served without a session (sign-in, health, ready).
	Public Perm = iota + 1
	// Authenticated routes require an Operator or Administrator.
	Authenticated
	// ReadOnly routes are explicitly available to Viewers.
	ReadOnly
	// Administrator routes manage instance-wide settings and access.
	Administrator
)

func (p Perm) String() string {
	switch p {
	case Public:
		return "public"
	case Authenticated:
		return "authenticated"
	case ReadOnly:
		return "read-only"
	case Administrator:
		return "administrator"
	}
	return "none"
}
