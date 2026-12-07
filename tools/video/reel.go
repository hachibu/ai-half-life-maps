package video

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Clip is a part of the full-length film, From to To seconds, played Speed times as fast.
type Clip struct{ From, To, Speed float64 }

// The walkthrough: a whole number of seconds, MinReelSeconds to MaxReelSeconds, and under Discord's 10 MB upload
// limit for accounts without Nitro (DiscordBytes leaves room for the container), so it can be posted straight into a
// channel. A longer reel is encoded at a lower bit rate to fit.
const (
	MinReelSeconds = 30
	MaxReelSeconds = 40
	reelSlack      = 0.05 // the clips may be this far off a whole second: Reel pads or trims the last frame
	DiscordBytes   = 9_500_000
	reelAudio      = 96_000 // bits per second
)

// Length is how long the clips play, in seconds.
func Length(clips []Clip) float64 {
	s := 0.0
	for _, c := range clips {
		s += (c.To - c.From) / c.Speed
	}
	return s
}

var (
	errNoClips   = errors.New("no clips")
	errBadClip   = errors.New("bad clip")
	errBadLength = errors.New("the walkthrough is not the right length")
	errTooLarge  = errors.New("the walkthrough is over the Discord size limit")
)

// CheckReel says what's wrong with a clip list: every clip forwards in time, Speed 0.5 to 2 (ffmpeg's atempo keeps
// the pitch in that range), and a whole number of seconds long, MinReelSeconds to MaxReelSeconds (give or take
// reelSlack).
func CheckReel(clips []Clip) error {
	if len(clips) == 0 {
		return errNoClips
	}
	for i, c := range clips {
		if c.From < 0 || c.To <= c.From || c.Speed < 0.5 || c.Speed > 2 {
			return fmt.Errorf("%w %d: %+v", errBadClip, i, c)
		}
	}
	if _, ok := WholeSeconds(Length(clips)); !ok {
		return fmt.Errorf("%w: %.2f s (it must be a whole number of seconds, %d to %d)", errBadLength, Length(clips), MinReelSeconds, MaxReelSeconds)
	}
	return nil
}

// WholeSeconds is secs as the whole number of seconds a walkthrough is cut to, and whether it is one: within
// reelSlack of a whole number from MinReelSeconds to MaxReelSeconds.
func WholeSeconds(secs float64) (int, bool) {
	n := int(math.Round(secs))
	return n, math.Abs(secs-float64(n)) <= reelSlack && n >= MinReelSeconds && n <= MaxReelSeconds
}

// reelFilter is the ffmpeg filter graph that cuts the clips out of input 0, speeds them up and joins them: a white
// flash into each clip after the first, a fade to black at the end; [a] is the soundtrack cut the same way (the
// speed-up keeps its pitch).
func reelFilter(clips []Clip) string {
	var b strings.Builder
	end := Length(clips)
	for i, c := range clips {
		l := (c.To - c.From) / c.Speed
		fmt.Fprintf(&b, "[0:v]trim=%g:%g,setpts=(PTS-STARTPTS)/%g,fps=%d", c.From, c.To, c.Speed, FPS)
		if i > 0 {
			b.WriteString(",fade=t=in:st=0:d=0.3:color=white")
		}
		fmt.Fprintf(&b, "[v%d];", i)
		fmt.Fprintf(&b, "[0:a]atrim=%g:%g,asetpts=PTS-STARTPTS,atempo=%g,afade=t=in:d=0.08,afade=t=out:st=%g:d=0.12[a%d];",
			c.From, c.To, c.Speed, max(l-0.12, 0), i)
	}
	for i := range clips {
		fmt.Fprintf(&b, "[v%d][a%d]", i, i)
	}
	// the fades end at the whole second; a frame short is cloned (video) or silent (audio), and Reel cuts at exactly that
	n, _ := WholeSeconds(end)
	end = min(end, float64(n))
	fmt.Fprintf(&b, "concat=n=%d:v=1:a=1[vc][ac];[ac]afade=t=out:st=%g:d=0.8,apad=pad_dur=1[a];", len(clips), end-0.8)
	fmt.Fprintf(&b, "[vc]fade=t=out:st=%g:d=0.6,tpad=stop_mode=clone:stop_duration=1,format=yuv420p[v]", end-0.6)
	return b.String()
}

// Reel cuts the walkthrough out of the full-length film (in: make video's video/full.mp4) into out: two-pass H.264 at the bit rate that fills
// DiscordBytes, capped at 2.5 Mbit/s.
func Reel(in, out string, clips []Clip) error {
	if err := CheckReel(clips); err != nil {
		return err
	}
	secs := Length(clips)
	whole, _ := WholeSeconds(secs)
	kbps := min(2500, int((DiscordBytes*8*0.94/secs-reelAudio)/1000))
	log := filepath.Join(filepath.Dir(out), "reel2pass")
	ff := func(args ...string) error {
		cmd := exec.CommandContext(context.Background(), "ffmpeg", append([]string{"-y", "-loglevel", "error", "-i", in}, args...)...) //nolint:gosec // a fixed program with this package's own arguments
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	vid := []string{"-c:v", "libx264", "-preset", "medium", "-b:v", fmt.Sprintf("%dk", kbps), "-passlogfile", log}
	// both passes run the same graph (audio included), so the encoder sees the same frames in each
	// -map_chapters -1 and -dn: the film's chapter track would make players show a video as long as the film
	graph := []string{
		"-filter_complex", reelFilter(clips), "-map", "[v]", "-map", "[a]", "-map_chapters", "-1", "-dn",
		"-t", strconv.Itoa(whole), "-c:a", "aac", "-b:a", strconv.Itoa(reelAudio),
	}
	if err := ff(append(append(graph, vid...), "-pass", "1", "-f", "mp4", os.DevNull)...); err != nil {
		return err
	}
	if err := ff(append(append(graph, vid...), "-pass", "2", "-movflags", "+faststart", out)...); err != nil {
		return err
	}
	for _, f := range []string{log + "-0.log", log + "-0.log.mbtree"} {
		_ = os.Remove(f)
	}
	st, err := os.Stat(out)
	if err != nil {
		return err
	}
	if st.Size() > DiscordBytes {
		return fmt.Errorf("%w: %s is %d bytes", errTooLarge, out, st.Size())
	}
	fmt.Printf("%s: %d s, %.1f MB\n", out, whole, float64(st.Size())/1e6)
	return nil
}
