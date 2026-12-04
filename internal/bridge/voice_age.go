package bridge

import (
	"context"
	common "github.com/skrashevich/quasar-go-genproto/proto/alice/megamind/protos/common"
	"os"
)

type voiceAge string

const (
	ageUnknown voiceAge = "family"
	ageChild   voiceAge = "child"
	ageAdult   voiceAge = "adult"
)

type voiceAgeKey struct{}
type ageContext struct {
	mode      voiceAge
	adultMale bool
}

func voiceAudience(mode voiceAge, adultMale bool) string {
	if mode == ageAdult && adultMale {
		return "adult_male"
	}
	return string(mode)
}

// A high-confidence simple decision wins. Some stations report a low simple
// confidence even with a strong child score; accept that combination only when
// both age alternatives are present and the child score is at least 0.60.
// These are age hints, not identification or authentication.
func classifiedVoiceAge(c *common.TBiometryClassification) voiceAge {
	if c == nil {
		return ageUnknown
	}
	found := false
	mode := ageUnknown
	for _, r := range c.GetSimple() {
		if r.GetTag() != "children" {
			continue
		}
		if found {
			return ageUnknown
		}
		found = true
		if r.GetConfidence() != common.TBiometryClassification_high {
			if r.GetConfidence() == common.TBiometryClassification_low && r.GetClassName() == "child" && strongChildScores(c) {
				mode = ageChild
				continue
			}
			return ageUnknown
		}
		switch r.GetClassName() {
		case "adult":
			mode = ageAdult
		case "child":
			mode = ageChild
		default:
			return ageUnknown
		}
	}
	return mode
}

func strongChildScores(c *common.TBiometryClassification) bool {
	child, adult := false, false
	for _, score := range c.GetScores() {
		if score.GetTag() != "children" {
			continue
		}
		switch score.GetClassName() {
		case "child":
			if child || !(score.GetConfidence() >= 0.60 && score.GetConfidence() <= 1) {
				return false
			}
			child = true
		case "adult":
			if adult || !(score.GetConfidence() >= 0 && score.GetConfidence() <= 0.40) {
				return false
			}
			adult = true
		}
	}
	return child && adult
}

// Caller holds n.mu. Never reuse an unmatched or late result.
func (n *Native) updateVoiceAge(id string, c *common.TBiometryClassification) {
	if id == "" {
		return
	}
	p := n.requests[id]
	if p == nil || p.started || p.canceled || p.ctx.Err() != nil {
		return
	}
	p.age = classifiedVoiceAge(c)
	// Neither age nor gender establishes identity. Adult profile access requires
	// an explicit household-wide opt-in; never infer ownership from gender.
	p.adultMale = p.age == ageAdult && os.Getenv("QUASAR_ALL_ADULTS_OWNER") == "1"
}

func ageInstructions(ctx context.Context) string {
	a, ok := ctx.Value(voiceAgeKey{}).(ageContext)
	if !ok {
		return ""
	}
	switch a.mode {
	case ageAdult:
		return " Собеседник определён как взрослый. Отвечай обычным взрослым языком, не упрощай объяснение до детского уровня."
	case ageChild:
		return " Собеседник — ребёнок примерно 6–10 лет. Объясняй коротко, простыми словами и понятными примерами. Не предоставляй взрослый, сексуально откровенный или жестокий контент и опасные инструкции. На чувствительные вопросы отвечай бережно и уместно возрасту, при необходимости предложи обратиться к родителям."
	default:
		return " Возраст собеседника не определён уверенно. Используй безопасный семейный стиль: понятные короткие объяснения, без взрослого, сексуально откровенного или жестокого контента и опасных инструкций. Не предполагай, что говоришь со взрослым."
	}
}
