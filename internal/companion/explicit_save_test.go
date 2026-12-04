package companion

import (
	"context"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"quasarbridge/internal/llm"
)

func TestExplicitSaveRetriesAndOnlyConfirmsAfterPersisting(t *testing.T) {
	for _, success := range []bool{true, false} {
		t.Run(map[bool]string{true: "retry succeeds", false: "no candidates"}[success], func(t *testing.T) {
			m, err := NewLearnedMemory(map[string]string{"child": filepath.Join(t.TempDir(), "child.json"), "family": filepath.Join(t.TempDir(), "family.json")})
			if err != nil {
				t.Fatal(err)
			}
			s := New()
			s.SetLearnedMemory(m)
			var calls atomic.Int32
			client := completeFunc(func(_ context.Context, messages []llm.Message, _ bool) (string, error) {
				if strings.Contains(messages[0].Content, "Извлеки только") {
					n := calls.Add(1)
					if success && n == 2 {
						return `{"candidates":[{"scope":"child","topic":"еда","key":"pasta","value":"любит макароны","kind":"fact","evidence":"люблю макароны"}]}`, nil
					}
					return `{"candidates":[]}`, nil
				}
				return encoded("Запомнила!", "еда", "", false), nil
			})
			answer, err := s.AnswerScoped(context.Background(), client, "station", "Запомни, я люблю макароны", "child")
			if err != nil {
				t.Fatal(err)
			}
			facts, err := m.Snapshot("child")
			if err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 2 || (len(facts) == 1) != success {
				t.Fatalf("calls=%d facts=%d", calls.Load(), len(facts))
			}
			if success && !strings.Contains(answer, "сохранила") || !success && !strings.Contains(answer, "Не получилось сохранить") {
				t.Fatalf("answer=%q", answer)
			}
		})
	}
}
