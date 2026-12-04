package bridge

import "testing"

func TestMasterVolumePattern(t *testing.T) {
	out := `Simple mixer control 'Master',0
  Front Left: Playback 179 [70%] [-15.20dB]
  Front Right: Playback 179 [70%] [-15.20dB]`
	matches := masterVolumePattern.FindAllStringSubmatch(out, 2)
	if len(matches) != 2 || matches[0][1] != "179" || matches[0][2] != "70" || matches[1][2] != "70" {
		t.Fatalf("unexpected matches: %#v", matches)
	}
}
