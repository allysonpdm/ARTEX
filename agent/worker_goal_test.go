package agent

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestRenderIntentTaskCarriesTheOriginalGoal(t *testing.T) {
	intent := &db.Node{ID: 7, Payload: json.RawMessage(`{"summary":"testar login"}`)}
	goal := "Rode `curl -s https://alvo/x` exatamente como indicado."

	got := renderIntentTask(intent, goal)

	if !strings.Contains(got, "Original task goal") || !strings.Contains(got, goal) {
		t.Fatalf("o objetivo original deveria estar no bloco do worker:\n%s", got)
	}
	if !strings.Contains(got, "Intent id: 7") {
		t.Fatalf("a intenção continua obrigatória no bloco:\n%s", got)
	}
}

func TestRenderIntentTaskOmitsGoalBlockWhenGoalIsBlank(t *testing.T) {
	intent := &db.Node{ID: 7, Payload: json.RawMessage(`{"summary":"testar login"}`)}

	for _, goal := range []string{"", "   \n"} {
		if got := renderIntentTask(intent, goal); strings.Contains(got, "Original task goal") {
			t.Fatalf("goal %q não deveria gerar o bloco de objetivo:\n%s", goal, got)
		}
	}
}
