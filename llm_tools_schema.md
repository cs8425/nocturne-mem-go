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
        "description": "在給定的父路徑下建立新記憶。title 用來生成路徑片段。",
        "parameters": {
          "type": "object",
          "properties": {
            "parent_uri": {
              "type": "string",
              "description": "父記憶的 URI。若為空，則建立根層級記憶。範例：default://config 或空字串"
            },
            "content": {
              "type": "string",
              "description": "記憶的內容文本"
            },
            "priority": {
              "type": "integer",
              "description": "優先級（0-10），用於搜尋排序"
            },
            "disclosure": {
              "type": "string",
              "description": "揭露層級：public、internal、secret"
            },
            "title": {
              "type": "string",
              "description": "記憶標題，用於生成路徑片段。必須非空且在父路徑下唯一"
            }
          },
          "required": ["content", "title"]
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
        "description": "更新記憶內容或邊界屬性（優先級、揭露）。",
        "parameters": {
          "type": "object",
          "properties": {
            "uri": {
              "type": "string",
              "description": "記憶 URI"
            },
            "old_string": {
              "type": "string",
              "description": "要替換的舊字串。若為空，則不做字串替換"
            },
            "new_string": {
              "type": "string",
              "description": "替換的新字串。需與 old_string 配合使用"
            },
            "append_text": {
              "type": "string",
              "description": "追加到內容末尾的文本。若為空，則不追加"
            },
            "priority": {
              "type": ["integer", "null"],
              "description": "新的優先級。若為 null，則不修改"
            },
            "disclosure": {
              "type": ["string", "null"],
              "description": "新的揭露層級。若為 null，則不修改"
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
        "description": "刪除指定 URI 的記憶。若有其他別名，僅刪除該路徑；否則刪除整個記憶節點。",
        "parameters": {
          "type": "object",
          "properties": {
            "uri": {
              "type": "string",
              "description": "記憶 URI"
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
        "description": "為現有記憶建立別名（另一條路徑指向同一記憶）。",
        "parameters": {
          "type": "object",
          "properties": {
            "new_uri": {
              "type": "string",
              "description": "新別名的路徑"
            },
            "target_uri": {
              "type": "string",
              "description": "目標記憶的 URI"
            },
            "priority": {
              "type": "integer",
              "description": "別名的優先級（獨立於目標記憶）"
            },
            "disclosure": {
              "type": "string",
              "description": "別名的揭露層級"
            }
          },
          "required": ["new_uri", "target_uri"]
        }
      }
    },
    {
      "type": "function",
      "function": {
        "name": "memory_manage_triggers",
        "description": "管理記憶的關鍵詞觸發標籤（用於分類與搜尋）。",
        "parameters": {
          "type": "object",
          "properties": {
            "uri": {
              "type": "string",
              "description": "記憶 URI"
            },
            "add": {
              "type": "array",
              "items": {"type": "string"},
              "description": "要新增的關鍵詞列表。範例：[\"重要\", \"待辦\"]"
            },
            "remove": {
              "type": "array",
              "items": {"type": "string"},
              "description": "要移除的關鍵詞列表"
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
        "description": "全文搜尋記憶內容與路徑。",
        "parameters": {
          "type": "object",
          "properties": {
            "query": {
              "type": "string",
              "description": "搜尋字串"
            },
            "domain": {
              "type": "string",
              "description": "限制搜尋的域名。若為空，則搜尋全部域名"
            },
            "limit": {
              "type": "integer",
              "description": "返回結果數量上限。若為 0 或負數，則預設 50"
            }
          },
          "required": ["query"]
        }
      }
    }
  ]
}
```

## 回傳格式

每個 tool call 的回傳應為 JSON 字符串：

### memory_create 回傳
```json
{
  "uri": "default://config/item1"
}
```

### memory_read 回傳
```json
{
  "uri": "default://config/item1",
  "content": "具體設定項目",
  "priority": 5,
  "disclosure": "internal",
  "aliases": ["default://config/alias"],
  "children": ["default://config/item1/sub"]
}
```

### memory_update 回傳
```json
{
  "success": true
}
```

### memory_delete 回傳
```json
{
  "success": true
}
```

### memory_add_alias 回傳
```json
{
  "success": true,
  "alias_uri": "default://config/alias"
}
```

### memory_manage_triggers 回傳
```json
{
  "keywords": ["重要", "待辦"]
}
```

### memory_search 回傳
```json
{
  "results": [
    {
      "uri": "default://config",
      "snippet": "我的核心設定",
      "priority": 10,
      "disclosure": "public"
    },
    {
      "uri": "default://config/item1",
      "snippet": "具體設定項目",
      "priority": 5,
      "disclosure": "internal"
    }
  ]
}
```

## 實作範例

### Go 實作（wrapper）

```go
// 簡單的 tool call wrapper（供參考）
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
		uri, err := svc.CreateMemory(parentURI, content, 0, "", title)
		if err != nil {
			return ToolResponse{Error: err.Error()}
		}
		return ToolResponse{URI: uri}
	// ... 其他 cases
	default:
		return ToolResponse{Error: "unknown tool"}
	}
}
```

## 最佳實踐

1. **URI 統一格式**：使用 `domain://path` 格式，便於 LLM 理解分層結構。
2. **優先級排序**：搜尋結果按優先級排序，重要記憶優先展示。
3. **揭露層級**：用 `public` / `internal` / `secret` 區分記憶敏感度。
4. **關鍵詞標籤**：幫助 LLM 組織與快速檢索相關記憶。
5. **別名機制**：同一記憶可用多個路徑存取，適應不同上下文。

