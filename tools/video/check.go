package video

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
)

// Limits CheckFile holds a finished walkthrough to.
const (
	darkLevel    = 50.0 // a frame whose mean luma is under this is dark
	maxDarkShare = 0.03 // of the frames before the closing fade
	closingFade  = 1.0  // seconds at the end that may be dark
)

var (
	errStreams = errors.New("the walkthrough must be one video and one audio stream")
	errLength  = errors.New("the walkthrough is not a whole number of seconds long, or its streams differ")
	errDark    = errors.New("too many dark frames")
)

type probeOut struct {
	Streams []struct {
		CodecType string `json:"codec_type"`
		Duration  string `json:"duration"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
		Size     string `json:"size"`
	} `json:"format"`
}

// CheckFile checks a finished walkthrough: one video and one audio stream (a leftover chapter or data track made
// players show the film's length), the same whole number of seconds (MinReelSeconds to MaxReelSeconds) in the container and
// in both streams, under DiscordBytes,
// and no more than 3% dark frames (mean luma under 50) outside the last second's fade to black.
func CheckFile(path string) error {
	out, err := exec.CommandContext(context.Background(), "ffprobe", "-v", "error", "-show_entries", //nolint:gosec // a fixed program with the file the caller named
		"format=duration,size:stream=codec_type,duration", "-of", "json", path).Output()
	if err != nil {
		return fmt.Errorf("ffprobe %s: %w", path, err)
	}
	var p probeOut
	if err := json.Unmarshal(out, &p); err != nil {
		return err
	}
	if len(p.Streams) != 2 || p.Streams[0].CodecType == p.Streams[1].CodecType {
		return fmt.Errorf("%w: %s has %d streams", errStreams, path, len(p.Streams))
	}
	lens := []string{p.Format.Duration}
	for _, s := range p.Streams {
		lens = append(lens, s.Duration)
	}
	secs := 0
	for i, l := range lens {
		d, err := strconv.ParseFloat(l, 64)
		n, ok := WholeSeconds(d)
		if err != nil || !ok || (i > 0 && n != secs) {
			return fmt.Errorf("%w: %s has a %q s part (want %d to %d, all the same)", errLength, path, l, MinReelSeconds, MaxReelSeconds)
		}
		secs = n
	}
	if n, _ := strconv.Atoi(p.Format.Size); n > DiscordBytes {
		return fmt.Errorf("%w: %d bytes", errTooLarge, n)
	}
	return checkBrightness(path, float64(secs))
}

var lumaRe = regexp.MustCompile(`pts_time:([\d.]+)|YAVG=([\d.]+)`)

func checkBrightness(path string, secs float64) error {
	cmd := exec.CommandContext(context.Background(), "ffmpeg", "-v", "error", "-i", path, "-vf", //nolint:gosec // a fixed program with the file the caller named
		"signalstats,metadata=print:key=lavfi.signalstats.YAVG:file=-", "-f", "null", "-")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	var t float64
	var frames, dark int
	var darkAt []float64
	sc := bufio.NewScanner(pipe)
	for sc.Scan() {
		m := lumaRe.FindStringSubmatch(sc.Text())
		switch {
		case m == nil:
		case m[1] != "":
			t, _ = strconv.ParseFloat(m[1], 64)
		default:
			y, _ := strconv.ParseFloat(m[2], 64)
			if t <= secs-closingFade {
				frames++
				if y < darkLevel {
					dark++
					darkAt = append(darkAt, t)
				}
			}
		}
	}
	if err := cmd.Wait(); err != nil {
		return err
	}
	if frames == 0 {
		return fmt.Errorf("%w: no frames read from %s", errDark, path)
	}
	if share := float64(dark) / float64(frames); share > maxDarkShare {
		return fmt.Errorf("%w: %d of %d frames are under luma %.0f (first at %.1f s); AutoExpose should lift them",
			errDark, dark, frames, darkLevel, darkAt[0])
	}
	fmt.Printf("%s: %d frames, %d dark\n", path, frames, dark)
	return nil
}
