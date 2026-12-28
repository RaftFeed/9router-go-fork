package chat

import (
	"encoding/json"
	"strings"
	"testing"

	"9router/proxy/internal/guardrails"
)

func detailPayloadFixture(maskedKey string, messages []any) map[string]any {
	return map[string]any{
		"id":             "1-mock/mock-model",
		"provider":       "openai-compatible-chat-bench",
		"model":          "mock/mock-model",
		"requestedModel": "mock/mock-model",
		"connectionId":   "bench-conn",
		"connName":       "mock",
		"apiKey":         maskedKey,
		"status":         "success",
		"timestamp":      "2026-12-03T00:00:00.000Z",
		"latency":        map[string]int64{"ttft": 5, "total": 20},
		"tokens":         map[string]int{"prompt_tokens": 10, "completion_tokens": 2},
		"request":        map[string]any{"messages": messages},
		"response":       map[string]any{"content": "Hello world"},
	}
}

// A gateway-masked key alone must not trigger a full detector walk (#1737).
// Assert the gate and the actual decode path directly. Process-wide allocation
// counters also include unrelated goroutines and vary across platforms.
func TestRedactStoredSecretsSkipsWalkWhenOnlyTheMaskedKeyCarriesALiteral(t *testing.T) {
	payload := detailPayloadFixture(maskAPIKey("sk-mock-key-1234"),
		[]any{map[string]any{"role": "user", "content": "Hello"}})
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !guardrails.HasSecretShape(raw) {
		t.Fatal("fixture must trigger the gate before excluding the masked key")
	}

	gate := marshalForSecretGate(payload)
	if len(gate) == 0 || guardrails.HasSecretShape(gate) {
		t.Fatal("the masked key alone must leave the secret gate closed")
	}

	// The slow path decodes into map[string]any, losing the typed token map.
	got := redactStoredSecrets(payload)
	if _, ok := got["tokens"].(map[string]int); !ok {
		t.Fatalf("clean payload was decoded again: tokens type = %T", got["tokens"])
	}
}

func BenchmarkRedactStoredSecretsMaskedKey(b *testing.B) {
	payload := detailPayloadFixture(maskAPIKey("sk-mock-key-1234"),
		[]any{map[string]any{"role": "user", "content": "Hello"}})
	b.ReportAllocs()
	for b.Loop() {
		redactStoredSecrets(payload)
	}
}

// TestRedactStoredSecretsStillMasksAPastedCredential is the control: a real
// credential in the stored request must still be masked, so removing the
// masked-key false positive cannot become a leak.
func TestRedactStoredSecretsStillMasksAPastedCredential(t *testing.T) {
	pasted := "sk-" + "live-" + "abcdefghijklmnopqrstuvwxyz012345"
	payload := detailPayloadFixture(maskAPIKey("sk-mock-key-1234"),
		[]any{map[string]any{"role": "user", "content": "use my key " + pasted}})
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !guardrails.HasSecretShape(raw) {
		t.Fatalf("gate did not fire on a payload carrying a real credential")
	}
	got := redactStoredSecrets(payload)
	out, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if strings.Contains(string(out), pasted) {
		t.Fatalf("the pasted credential survived the redaction: %s", out)
	}
}
