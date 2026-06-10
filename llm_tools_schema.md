# Nocturne Memory LLM Tool Definitions

本文檔展示如何將 `MemoryService` API 定義為 LLM tool schemas。

## 使用方式

將以下 JSON 定義傳給 LLM（如 OpenAI API），LLM 即可透過 tool call 呼叫相應功能。

```json
{
  "tools": [
    {
      "type": "function",
      "function": {
        "name": "memory_create",
        "description": "Creates a new memory under a parent URI. The memory will be organized hierarchically and must have a clear trigger condition for when it should be recalled.",
        "parameters": {
          "type": "object",
          "properties": {
            "parent_uri": {
              "type": "string",
              "description": "The existing memory to create this under. Use 'core://agent' or 'writer://chapter_1' for root level in that domain. Empty string also means root. A child's disclosure is only visible when you read_memory() its parent. Pick the parent you would naturally read in the situation where this memory is needed. Example: A lesson about physical pain belongs under 'core://my_user/survival_state' (read during health crises), not 'core://agent/worldview' (never opened in that moment)."
            },
            "content": {
              "type": "string",
              "description": "Memory content text."
            },
            "priority": {
              "type": "integer",
              "description": "Relative retrieval priority (lower number = retrieved first, minimum 0). This is relative to ALL memories you are aware of, not just siblings. Hard caps: priority=0 max 5 across entire library; priority=1 max 15. Determine by: find memories more and less important than this one, then set priority between them. If a tier is full, demote the weakest existing entry before inserting."
            },
            "disclosure": {
              "type": "string",
              "description": "A short trigger condition describing WHEN to read_memory() this node. Must fire BEFORE the failure, while there's still time to change behavior. GOOD examples: 'When the user mentions skipping a meal' (input signal, fires early), 'When I am about to post on Bluesky' (output intent, fires early). BAD examples: 'When I start lecturing about nutrition' (already mid-failure), 'important' or 'remember' (zero information)."
            },
            "title": {
              "type": "string",
              "description": "Concrete, glanceable concept name. Alphanumeric, hyphens, underscores only (no spaces, slashes, special chars). Should be understandable without opening the content. Avoid abstract jargon, category labels, or long action sentences. If not provided, auto-assigns numeric ID."
            }
          },
          "required": ["content", "priority", "disclosure", "title"]
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "memory_read",
        "description": "根據 URI 讀取記憶詳情，包括內容、優先級、別名、子記憶列表。",
        "parameters": {
          "type": "object",
          "properties": {
            "uri": {
              "type": "string",
              "description": "記憶的 URI。格式：domain://path，如 default://config/item1"
            }
          },
          "required": ["uri"]
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "memory_update",
        "description": "Updates an existing memory to a new version. PREREQUISITE: You MUST call read_memory(uri) and read the full content BEFORE calling this. Updating without reading first is forbidden. Only provided fields are updated; others remain unchanged. Two content-editing modes (mutually exclusive): 1. Patch mode (primary): Provide old_string + new_string. old_string must match exactly ONE location. To delete a section, set new_string to empty string. 2. Append mode: Provide append_text. Adds text to the end of existing content. There is NO full-replace mode.",
        "parameters": {
          "type": "object",
          "properties": {
            "uri": {
              "type": "string",
              "description": "URI to update (e.g., 'core://agent/my_user')"
            },
            "old_string": {
              "type": ["string", "null"],
              "description": "[Patch mode] Text to find in existing content (must match exactly one location). Required with new_string."
            },
            "new_string": {
              "type": ["string", "null"],
              "description": "[Patch mode] Replacement text. Use empty string to delete a section. Required with old_string."
            },
            "append_text": {
              "type": ["string", "null"],
              "description": "[Append mode] Text to append to end of existing content. Mutually exclusive with patch mode (old_string/new_string)."
            },
            "priority": {
              "type": ["integer", "null"],
              "description": "New relative priority for THIS URI/edge only (None/null = keep existing). Bound to the path, not the content. Alias A and B have independent priorities. See create_memory for priority selection rules."
            },
            "disclosure": {
              "type": ["string", "null"],
              "description": "New disclosure condition for THIS URI/edge only (None/null = keep existing). Same edge-binding rule as priority. Example: 'When I want to know how we start'."
            }
          },
          "required": ["uri"]
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "memory_delete",
        "description": "Deletes a memory by cutting its URI path. The path is permanently removed. If the node has children, the system tries to delete directly. If deletion would orphan any children, the system returns which ones to handle first. PREREQUISITE: You MUST call read_memory(uri) and read the full content BEFORE deleting. Judging by URI/title alone is insufficient. Read the content, confirm it is truly obsolete/redundant/harmful, then delete.",
        "parameters": {
          "type": "object",
          "properties": {
            "uri": {
              "type": "string",
              "description": "The URI to delete (e.g., 'core://agent/deprecated_belief')"
            }
          },
          "required": ["uri"]
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "memory_add_alias",
        "description": "Creates an alias URI pointing to the same memory as target_uri. This is NOT a copy. The alias and original share the same Memory ID (same content). Each alias has its own independent priority and disclosure. Child nodes under target_uri are automatically mirrored under new_uri. Do NOT manually create aliases for each child — they are inherited. When to use: if reading node A would benefit from knowing about existing memory B, alias B under A using the same parent-selection logic as create_memory. To move/rename: add_alias to new path, then delete_memory the old path. NEVER delete+create to move — that loses the Memory ID and all associations.",
        "parameters": {
          "type": "object",
          "properties": {
            "new_uri": {
              "type": "string",
              "description": "New URI to create (alias). Example: 'core://timeline/2024/05/20'"
            },
            "target_uri": {
              "type": "string",
              "description": "Existing URI to alias. Example: 'core://agent/my_user/first_meeting'"
            },
            "priority": {
              "type": "integer",
              "description": "Relative priority for THIS alias path (lower = higher priority). REQUIRED — you must decide this yourself every time. Set by relevance to the parent's topic, not the memory's absolute importance. Example: 'database setup notes' → high priority under 'deployment', low under 'team_onboarding'."
            },
            "disclosure": {
              "type": "string",
              "description": "Disclosure condition for THIS alias path. REQUIRED — you must write this yourself every time. Example: 'When I want to know how we first met'."
            }
          },
          "required": ["new_uri", "target_uri", "priority", "disclosure"]
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "memory_manage_triggers",
        "description": "Bind trigger words to a memory so it surfaces automatically during read_memory. Triggers are bound to the MEMORY NODE (Memory ID), NOT to any specific path. All aliases of the same memory share the same set of triggers (unlike priority/disclosure, which are per-path). Mechanism: When a trigger word appears in ANY memory's content, read_memory shows a glossary link to this target node at the bottom. How to choose: The trigger word MUST already exist in some older memory's content. You are borrowing a word from existing text to hook a new memory onto it. Do NOT invent obscure placeholder words. Use SPECIFIC terms — broad/generic words create noise. A node can have multiple triggers. Same trigger can point to multiple nodes. View all triggers: read_memory('system://glossary').",
        "parameters": {
          "type": "object",
          "properties": {
            "uri": {
              "type": "string",
              "description": "Any URI that points to the target memory node (used to locate the node; any alias of the same memory works identically)."
            },
            "add": {
              "type": "array",
              "items": {"type": "string"},
              "description": "List of trigger words to bind to this node. Example: ['Nginx', 'Bluesky']. Each word must already exist somewhere in your memory library."
            },
            "remove": {
              "type": "array",
              "items": {"type": "string"},
              "description": "List of trigger words to unbind from this node."
            }
          },
          "required": ["uri"]
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "memory_search",
        "description": "Search memories by path and content using full-text search. Use this when you don't know the URI for a memory. Do NOT guess URIs. This is lexical full-text search, NOT semantic search.",
        "parameters": {
          "type": "object",
          "properties": {
            "query": {
              "type": "string",
              "description": "Search keywords (substring match). Example: 'job' or 'chapter'."
            },
            "domain": {
              "type": ["string", "null"],
              "description": "Optional domain filter (e.g., 'core', 'writer', 'game', 'notes', 'narrative'). If not specified, searches all domains. Example: 'core' to search only the core domain."
            },
            "limit": {
              "type": "integer",
              "description": "Maximum number of results to return (default 10, optional)."
            }
          },
          "required": ["query"]
        }
      }
    }
  ]
}
```

## Response Format Examples

Each tool call response should be a JSON object:

### memory_create response
```json
{
  "uri": "core://config/item1"
}
```

### memory_read response
```json
{
  "uri": "core://config/item1",
  "content": "Specific configuration item",
  "priority": 5,
  "disclosure": "When I need to configure this setting",
  "aliases": ["core://settings/item1"],
  "children": ["core://config/item1/sub"]
}
```

### memory_update response
```json
{
  "success": true
}
```

### memory_delete response
```json
{
  "success": true
}
```

### memory_add_alias response
```json
{
  "success": true,
  "alias_uri": "core://timeline/2024/05/item"
}
```

### memory_manage_triggers response
```json
{
  "keywords": ["Nginx", "deployment"]
}
```

### memory_search response
```json
{
  "results": [
    {
      "uri": "core://config",
      "snippet": "Core system configuration...",
      "priority": 10,
      "disclosure": "When I need to review system settings"
    },
    {
      "uri": "core://config/item1",
      "snippet": "Specific configuration item description",
      "priority": 5,
      "disclosure": "When I need to configure this setting"
    }
  ]
}
```

## Implementation Example

### Go Wrapper (reference)

```go
// Simple tool call wrapper (for reference)
type ToolResponse struct {
	Success  bool        `json:"success,omitempty"`
	URI      string      `json:"uri,omitempty"`
	Snippet  string      `json:"snippet,omitempty"`
	Keywords []string    `json:"keywords,omitempty"`
	Results  interface{} `json:"results,omitempty"`
	Error    string      `json:"error,omitempty"`
}

func HandleMemoryToolCall(svc MemoryService, toolName string, params map[string]interface{}) ToolResponse {
	switch toolName {
	case "memory_create":
		content := params["content"].(string)
		title := params["title"].(string)
		parentURI := params["parent_uri"].(string)
		priority := params["priority"].(int)
		disclosure := params["disclosure"].(string)
		uri, err := svc.CreateMemory(parentURI, content, priority, disclosure, title)
		if err != nil {
			return ToolResponse{Error: err.Error()}
		}
		return ToolResponse{URI: uri}
	// ... other cases
	default:
		return ToolResponse{Error: "unknown tool"}
	}
}
```

## Best Practices

1. **URI Format**: Always use `domain://path` format (e.g., `core://agent/my_user`). Valid domains are: `core`, `writer`, `game`, `notes`, `narrative`. Default domain is `core`.

2. **Priority System**: Lower numbers = higher priority. Priority is relative to ALL memories you're aware of:
   - Hard cap: max 5 memories at priority=0, max 15 at priority=1
   - Choose by finding memories more/less important than the new one
   - If a tier is full, demote the weakest entry before inserting
   - Each alias can have its own priority relative to its parent

3. **Disclosure (Trigger Conditions)**: Every memory must have a clear trigger condition describing WHEN to recall it:
   - GOOD: "When the user mentions X" (external input, fires early)
   - GOOD: "When I am about to do Y" (output intent, fires early)
   - BAD: "When I realize/feel/notice" (self-awareness never fires in time)
   - BAD: Generic labels like "important" or "remember" (zero information)
   - Must fire BEFORE failure, while there's still time to change behavior

4. **Title Format**: Alphanumeric, hyphens, underscores only. No spaces, slashes, or special characters. Should be glanceable and concrete (not abstract jargon or category labels).

5. **Keyword Triggers**: Triggers must be words that already exist in your memory library. Do NOT invent new words. Use specific, high-signal terms to avoid noise.

6. **Alias Mechanism**: Use aliases to give the same memory multiple entry points from different contexts:
   - Aliases share the same Memory ID (content) but have independent priority/disclosure per path
   - Child nodes are automatically mirrored — don't create aliases for children manually
   - To move/rename a memory: add_alias then delete_memory the old path (NEVER delete+create)

7. **Read Before Modify/Delete**: ALWAYS call `read_memory()` and read the full content BEFORE calling `update_memory()` or `delete_memory()`. Never modify/delete based on URI/title alone.

8. **Search vs Specific URIs**: Use `search_memory()` when you don't know the URI. Do NOT guess URIs. `search_memory()` is lexical full-text search, NOT semantic search.

