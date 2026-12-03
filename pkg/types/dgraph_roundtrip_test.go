package types

import (
	"encoding/json"
	"strings"
	"testing"
)

// LLM 原始输出格式：谓词是节点内的平铺键
const llmFormat = `{"set":[{"uid":"_:a","name":"软银","dgraph.type":"企业","aliases":["SB"],"投资":[{"uid":"_:b","confidence":0.85,"evidence":"证据","time":"2026-11-27"}]},{"uid":"_:b","name":"东京电力","dgraph.type":"企业","aliases":[]}]}`

// 旧版本序列化后存进 DB 的格式：谓词被包在 "predicates" 对象里
const legacyFormat = `{"set":[{"uid":"_:media_tek","name":"联发科技","dgraph.type":"企业","aliases":["MediaTek"],"predicates":{"研发":[{"uid":"_:soc","confidence":0,"evidence":"","time":"2027-01-01"}]}}]}`

func TestUnmarshalLLMFormat(t *testing.T) {
	var p DgraphPayload
	if err := json.Unmarshal([]byte(llmFormat), &p); err != nil {
		t.Fatalf("unmarshal llm format: %v", err)
	}
	if len(p.Set) != 2 {
		t.Fatalf("want 2 nodes, got %d", len(p.Set))
	}
	edges := p.Set[0].Predicates["投资"]
	if len(edges) != 1 || edges[0].Uid != "_:b" || edges[0].Confidence != 0.85 {
		t.Fatalf("bad edges: %+v", edges)
	}
	// 重新序列化后不应出现 "predicates" 对象键，谓词应保持平铺
	out, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("remarshal payload: %v", err)
	}
	if strings.Contains(string(out), `"predicates"`) {
		t.Fatalf("marshaled output contains predicates object: %s", out)
	}
	if !strings.Contains(string(out), `"投资"`) {
		t.Fatalf("marshaled output lost flat predicate: %s", out)
	}
}

func TestUnmarshalLegacyFormat(t *testing.T) {
	var p DgraphPayload
	if err := json.Unmarshal([]byte(legacyFormat), &p); err != nil {
		t.Fatalf("unmarshal legacy format: %v", err)
	}
	if len(p.Set) != 1 {
		t.Fatalf("want 1 node, got %d", len(p.Set))
	}
	edges := p.Set[0].Predicates["研发"]
	if len(edges) != 1 || edges[0].Uid != "_:soc" {
		t.Fatalf("bad edges: %+v", edges)
	}
}
