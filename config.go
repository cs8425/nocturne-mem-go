package nocturnemem

// RootNodeUUID is the sentinel root node UUID.
// All top-level edges use this as parent_uuid instead of NULL.
// This avoids SQLite's NULL != NULL uniqueness quirk.
const RootNodeUUID = "00000000-0000-0000-0000-000000000000"

// DefaultDomain is the default domain used when URI has no "domain://" prefix.
const DefaultDomain = "core"

// ValidDomains lists all allowed domain names for organizing memories.
var ValidDomains = []string{"core", "writer", "game", "notes", "narrative"}

// BootURIs defines the memory tree structure initialized on first startup.
// Key: namespace (empty string for default), Value: list of URIs to create.
// Example: {"": ["core://agent", "core://my_user", "core://agent/my_user"]}
var BootURIs = map[string][]string{
	"": {
		"core://agent",
		"core://my_user",
		"core://agent/my_user",
	},
}
