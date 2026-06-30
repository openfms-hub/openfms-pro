package tenant

// Context carries tenant and user identity through every service call.
// In single-tenant mode, TenantID is always "default".
// In multi-tenant mode, it is resolved from auth token or subdomain.
type Context struct {
	TenantID string
	UserID   string
	Roles    []string
}

// SingleTenant returns a context for single-tenant (private deploy) mode.
func SingleTenant() Context {
	return Context{TenantID: "default"}
}
