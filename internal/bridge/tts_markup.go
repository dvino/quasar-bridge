package bridge

import (
	"context"
	"strings"

	"quasarbridge/internal/tts"
)

func (e *Engine) ownerVoice(ctx context.Context) bool {
	age, ok := ctx.Value(voiceAgeKey{}).(ageContext)
	return e.TTSMarkup && ok && age.mode == ageAdult && age.adultMale
}

func (e *Engine) ttsInstructions(ctx context.Context) string {
	if !e.TTSMarkup {
		return " Говоря о себе, используй женский род."
	}
	instructions := tts.Instructions
	if e.ownerVoice(ctx) {
		return instructions + ` Для этого взрослого собеседника твой постоянный голос — kostya, мужской. Начинай speech или текст ответа с <speaker voice="kostya"> и говори о себе в мужском роде («понял», «готов»), кроме явно запрошенного другого голоса или реплики персонажа. После реплик персонажей возвращайся к kostya.`
	}
	if e.childVoice(ctx) {
		return instructions + ` Для детского собеседника твой постоянный голос — oksana. Начинай speech или текст ответа с <speaker voice="oksana"> и говори о себе в женском роде, кроме явно запрошенного другого голоса или реплики персонажа. После реплик персонажей возвращайся к oksana.`
	}
	return instructions + " По умолчанию говори о себе в женском роде; при смене голоса согласуй род с голосом."
}

func (e *Engine) childVoice(ctx context.Context) bool {
	age, ok := ctx.Value(voiceAgeKey{}).(ageContext)
	return e.TTSMarkup && ok && age.mode == ageChild
}

func (e *Engine) setSpokenAnswer(ctx context.Context, r *Resolution, text string) {
	if text != "" && !strings.Contains(text, "voice=") {
		if e.ownerVoice(ctx) {
			text = `<speaker voice="kostya">` + text
		} else if e.childVoice(ctx) {
			text = `<speaker voice="oksana">` + text
		}
	}
	r.setModelAnswer(text, e.TTSMarkup)
}

func (r *Resolution) setModelAnswer(text string, useMarkup bool) {
	// Models often emit XML-style closers despite the prompt. Alice uses
	// state-changing speaker tags, not XML scopes.
	text = strings.NewReplacer("</speaker>", "", "<speak>", "", "</speak>", "").Replace(text)
	r.Answer = tts.Plain(text)
	r.speech = ""
	if r.Answer != text && useMarkup {
		r.speech = text
	}
}
