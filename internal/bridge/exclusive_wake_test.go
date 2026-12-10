package bridge

import (
	"context"
	"testing"

	"quasarbridge/internal/companion"
	"quasarbridge/internal/dialogue"
	"quasarbridge/internal/llm"
)

func TestExclusiveWakeWordKeepsAliceAndChatGPTSeparate(t *testing.T) {
	e := &Engine{ExclusiveWakeWord: "яндекс", Companion: companion.New(), ExplicitConversations: true,
		DialogueClassifier: classifierFunc(func(context.Context, []llm.Message, bool) (string, error) {
			return `{"mode":"continue","kind":"game","model":"luna","effort":"none","ack":""}`, nil
		})}
	ctx := dialogue.WithSpeaker(context.WithValue(t.Context(), voiceInputKey{}, true), "fixture")
	e.conversationModes.apply(ctx, "start", true)
	for _, text := range []string{"давай поиграем", "какая погода"} {
		got := e.Decide(ctx, text)
		if got.Route != "yandex" || got.Source != "exclusive_wake_word" {
			t.Fatalf("stock voice %q: %+v", text, got)
		}
	}
	wrong := context.WithValue(ctx, wakewordTagKey{}, stationWakewordTag("другое"))
	if got := e.Decide(wrong, "погода"); got.Route != "yandex" {
		t.Fatalf("unknown word: %+v", got)
	}
	tagged := context.WithValue(ctx, wakewordTagKey{}, stationWakewordTag("яндекс"))
	if got := e.Decide(tagged, "Расскажи загадку"); got.Route != "llm" || got.Source != "companion_session" {
		t.Fatalf("family session: %+v", got)
	}
	if got := e.Decide(tagged, "Включи сказки"); got.Route != "llm" {
		t.Fatalf("named assistant: %+v", got)
	}
	// Text/API queries are not station voice activations and keep their routing.
	text := dialogue.WithSpeaker(t.Context(), "text-fixture")
	if got := e.Decide(text, "давай поиграем"); got.Route != "llm" {
		t.Fatalf("text query unexpectedly restricted: %+v", got)
	}
}

func TestExclusiveWakeAllowsRecognizedLocalLightCommands(t *testing.T) {
	c := &lightTestCommand{}
	e := &Engine{ExclusiveWakeWord: "яндекс", LocalCommand: c}
	ctx := dialogue.WithSpeaker(context.WithValue(t.Context(), voiceInputKey{}, true), "fixture")
	d := e.Decide(ctx, "Выключи свет")
	if d.Source != "local_command" || c.ran != 0 {
		t.Fatalf("light route: %+v, runs=%d", d, c.ran)
	}
	r, err := e.ResolveDecision(ctx, "Выключи свет", d)
	if err != nil || c.ran != 1 || r.Answer != "готово" {
		t.Fatalf("light execution: %+v err=%v runs=%d", r, err, c.ran)
	}
	if d := e.Decide(ctx, "какая погода"); d.Route != "yandex" {
		t.Fatalf("ordinary Alice request: %+v", d)
	}
}
