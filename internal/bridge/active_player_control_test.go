package bridge

import (
	"quasarbridge/internal/sound"
	"testing"
)

func TestActivePlayerStopBeforeCompanion(t *testing.T) {
	e := &Engine{ExplicitConversations: true}
	for _, text := range []string{"стоп", "пауза"} {
		ctx := sound.WithPlaybackState(t.Context(), sound.PlaybackState{Present: true, PlayerState: "Playing", StreamID: "stream"})
		d := e.Decide(ctx, text)
		if d.Route != "yandex" || d.Source != "active_player_control" {
			t.Fatalf("%q: %+v", text, d)
		}
		ctx = sound.WithPlaybackState(t.Context(), sound.PlaybackState{Present: true, PlayerState: "Playing"})
		if d := e.Decide(ctx, text); d.Source == "active_player_control" {
			t.Fatalf("missing stream: %+v", d)
		}
	}
}
