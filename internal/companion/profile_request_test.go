package companion

import (
	"context"
	"strings"
	"testing"

	"quasarbridge/internal/llm"
)

func TestFamilyProfileOnlyOnExplicitSelfQuery(t *testing.T) {
	for _, tc := range []struct {
		source, input string
		want          bool
	}{
		{"family", "А ты что про меня знаешь?", true},
		{"family", "Что ты обо мне помнишь?", true},
		{"family", "Расскажи сказку про меня", false},
		{"family", "Что ты знаешь о себе?", false},
		{"adult", "Что ты обо мне знаешь?", false},
	} {
		t.Run(tc.source+tc.input, func(t *testing.T) {
			s := New()
			if err := s.SetProfile(Profile{Base: "CHILD_PRIVATE", Modules: []Module{{ID: "private", Scope: "child", Triggers: []string{"загад"}, Content: "CHILD_DETAIL"}}}); err != nil {
				t.Fatal(err)
			}
			client := completeFunc(func(_ context.Context, msgs []llm.Message, _ bool) (string, error) {
				var all strings.Builder
				for _, m := range msgs {
					all.WriteString(m.Content)
				}
				if strings.Contains(all.String(), "CHILD_PRIVATE") != tc.want || strings.Contains(all.String(), "CHILD_DETAIL") != tc.want {
					t.Fatalf("wrong profile access")
				}
				return encoded("Хорошо.", "начали", "кот", true), nil
			})
			if _, err := s.AnswerWithAdultProfile(context.Background(), client, "test", tc.input, tc.source, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}
