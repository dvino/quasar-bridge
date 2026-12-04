package bridge

import (
	"context"
	"log/slog"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

var masterVolumePattern = regexp.MustCompile(`(?m)Front (?:Left|Right): Playback ([0-9]+) \[([0-9]+)%\]`)
var volumeSampleSlot = make(chan struct{}, 1)

// sampleMasterVolume is diagnostic only. It never changes the mixer and cannot
// hold up the audio protocol if amixer is missing or slow.
func sampleMasterVolume(request, phase string) {
	select {
	case volumeSampleSlot <- struct{}{}:
	default:
		return
	}
	go func() {
		defer func() { <-volumeSampleSlot }()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "/usr/bin/amixer", "sget", "Master").Output()
		if err != nil {
			return
		}
		matches := masterVolumePattern.FindAllSubmatch(out, 2)
		if len(matches) != 2 {
			return
		}
		left, err1 := strconv.Atoi(string(matches[0][2]))
		right, err2 := strconv.Atoi(string(matches[1][2]))
		if err1 == nil && err2 == nil {
			slog.Info("native_master_volume", "request", request, "phase", phase, "left_percent", left, "right_percent", right)
		}
	}()
}
