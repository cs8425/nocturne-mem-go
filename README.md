# Nocturne Memory Go

A Go implementation of Nocturne Memory - an embedded memory system designed for LLM agents.

## Overview

This library provides the `MemoryService` interface with support for:
- **Create/Read/Update/Delete Operations**: Hierarchical memory tree structure
- **Alias System**: Multiple paths can reference the same memory node
- **Priority & Disclosure Levels**: Control access levels and importance of memories
- **Keyword Triggers**: Search and organize memories using glossary tags
- **Full-Text Search**: Quickly query memory contents

## Design Goals

- **LLM-Friendly**: Each API has clear input/output definitions, easily convertible to tool call schemas
- **Storage-Agnostic**: Pluggable `Storage` interface supporting multiple backends (SQLite, BboltDB, etc.)
- **Embeddable**: Import as a Go library directly, no external services required
- **Testable**: In-memory mock storage for convenient unit testing

## Configuration

### Domains

Memories are organized by domain. Valid domains are defined in `config.go`:
- `core`: Core identity and agent memories (default)
- `writer`: Writer-specific memories
- `game`: Game-related memories
- `notes`: General notes
- `narrative`: Story and narrative contexts

URIs use the format `domain://path`, e.g., `core://agent` or `writer://characters`.

### Boot URIs

The system initializes with a default memory tree when the database is first created:
- `core://agent` - AI's identity and memories
- `core://my_user` - User-related memories
- `core://agent/my_user` - Relationship between agent and user

Customize this in `config.go` by modifying the `BootURIs` map.

## Usage

### Initialization

```go
// Using SQLite backend
storage := NewSQLiteStorage()
if err := storage.Open("memory.db"); err != nil {
    log.Fatal(err)
}
defer storage.Close()

// Create service
svc := NewMemoryService(storage)

// Initialize default memory tree on first run
if err := InitBootURIs(svc); err != nil {
    log.Printf("Note: boot URIs already exist or failed: %v", err)
    // Not a fatal error; boot URIs may already be initialized
}
```

### Basic Operations

```go
// Create root memory in 'core' domain
uri, _ := svc.CreateMemory("", "My Core Settings", 10, "public", "config")
// Result: "core://config" (uses default domain prefix)

// Create child memory
child, _ := svc.CreateMemory(uri, "Specific Settings Item", 5, "internal", "item1")
// Result: "core://config/item1"

// Read memory
view, _ := svc.ReadMemory(child)
fmt.Println(view.Content)   // "Specific Settings Item"
fmt.Println(view.Priority)  // 5

// Update memory content
svc.UpdateMemory(child, "Settings Item", "New Settings Item", "", nil, nil)

// Add alias using explicit domain
svc.AddAlias("core://settings/config-alias", uri, 8, "shortcut")

// Manage keyword triggers
keywords, _ := svc.ManageTriggers(uri, []string{"important", "todo"}, nil)

// Search within a domain
results, _ := svc.SearchMemory("Settings", "core", 10)

// Delete
svc.DeleteMemory(child)
```

## Architecture

- `config.go`: Configuration (domains, boot URIs, constants)
- `nocturne_mem.go`: MemoryService interface and data type definitions
- `service.go`: MemoryService implementation with business logic
- `init.go`: Initialization helpers (InitBootURIs)
- `sqlite_storage.go`: SQLite backend implementation
- `mock_storage.go`: In-memory mock for testing
- `api_unit_tests.go` / `mock_storage_test.go`: Unit tests
- `integration_test.go`: SQLite integration tests

## LLM Tool Definitions

See `llm_tools_schema.md` for how to expose MemoryService APIs as LLM tool calls.

## Acknowledgments

This Go implementation is based on the original [Nocturne Memory](https://github.com/Dataojitori/nocturne_memory) project, which provides a comprehensive hierarchical memory system for LLM agents. The original project showcases an innovative approach to memory organization with version control, disclosure-based retrieval, and semantic grouping.

We gratefully acknowledge the original project's design and architecture, which informed the structure of this Go rewrite.
