package plugin

// Plugin is the interface for business extension modules.
// A plugin self-registers via init() and declares its routes,
// menu items, and permissions without modifying core.
type Plugin interface {
	Name() string
	Version() string
	Init(registry *Registry) error
	Routes() []RouteDef
	MenuItems() []MenuItemDef
	Permissions() []PermissionDef
}

// RouteDef declares an HTTP route provided by a plugin.
type RouteDef struct {
	Method  string
	Path    string
	Handler string
}

// MenuItemDef declares a frontend menu entry.
type MenuItemDef struct {
	Label    string
	Icon     string
	Path     string
	Position int
}

// PermissionDef declares a permission key.
type PermissionDef struct {
	Name        string
	Description string
}

// Registry holds all registered plugins.
type Registry struct {
	plugins []Plugin
}

var globalRegistry = &Registry{}

// Register adds a plugin to the global registry.
func Register(p Plugin) {
	globalRegistry.plugins = append(globalRegistry.plugins, p)
}

// GetRegistry returns the global plugin registry.
func GetRegistry() *Registry {
	return globalRegistry
}

// All returns all registered plugins.
func (r *Registry) All() []Plugin {
	return r.plugins
}
