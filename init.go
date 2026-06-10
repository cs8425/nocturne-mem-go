package nocturnemem

import (
	"fmt"
	"strings"
)

// InitBootURIs creates the default memory tree from BootURIs configuration.
// This should be called once after creating the database to set up the initial
// memory structure (e.g., "core://agent", "core://my_user", etc.).
func InitBootURIs(svc MemoryService) error {
	for namespace, uris := range BootURIs {
		// For now, we ignore namespace (it's for multi-tenant support).
		// Future: could use namespace as a prefix or separate storage partition.
		_ = namespace

		for _, uri := range uris {
			if err := createBootURI(svc, uri); err != nil {
				return fmt.Errorf("failed to create boot URI %q: %w", uri, err)
			}
		}
	}
	return nil
}

// createBootURI creates a single boot URI (and its parent path if needed).
// Example: "core://agent/my_user" will create "core://agent" and "core://agent/my_user".
func createBootURI(svc MemoryService, uri string) error {
	domain, path := parseURI(uri)

	// Split the path into segments and create intermediate nodes
	segments := strings.Split(path, "/")
	currentPath := ""

	for i, segment := range segments {
		if segment == "" {
			continue
		}

		if currentPath != "" {
			currentPath += "/"
		}
		currentPath += segment

		// Build the full URI for this segment
		fullURI := domain + "://" + currentPath

		// Try to read; if it doesn't exist, create it
		if _, err := svc.ReadMemory(fullURI); err == nil {
			// Already exists, skip
			continue
		}

		// Build parent URI
		var parentURI string
		if i > 0 {
			parentPath := strings.Join(segments[:i], "/")
			parentURI = domain + "://" + parentPath
		}
		// else: parentURI = "" (root level)

		// Create the node
		if _, err := svc.CreateMemory(parentURI, "", 0, "public", segment); err != nil {
			return err
		}
	}

	return nil
}
