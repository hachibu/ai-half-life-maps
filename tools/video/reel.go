package video

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Clip is a part of the full walkthrough, From to To seconds, played Speed times as fast.
type Clip struct{ From, To, Speed float64 }

// The Discord clip: at most MaxReel seconds, and under Discord's 10 MB upload limit for accounts without Nitro
// (DiscordBytes leaves room for the container), so it can be posted straight into a channel.
const (
	MaxReel      = 31.0
	DiscordBytes = 9_500_000
	reelAudio    = 96_000 // bits per second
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
	errNoClips  = errors.New("no clips")
	errBadClip  = errors.New("bad clip")
	errTooLong  = errors.New("the Discord clip is too long")
	errTooLarge = errors.New("the Discord clip is over the size limit")
)

// CheckReel says what's wrong with a clip list: every clip forwards in time, Speed 0.5 to 2 (ffmpeg's atempo keeps
// the pitch in that range), and MaxReel seconds at most in all.
func CheckReel(clips []Clip) error {
	if len(clips) == 0 {
		return errNoClips
	}
	for i, c := range clips {
		if c.From < 0 || c.To <= c.From || c.Speed < 0.5 || c.Speed > 2 {
			return fmt.Errorf("%w %d: %+v", errBadClip, i, c)
		}
	}
	if l := Length(clips); l > MaxReel {
		return fmt.Errorf("%w: %.1f s (at most %.0f s)", errTooLong, l, MaxReel)
	}
	return nil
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
	fmt.Fprintf(&b, "concat=n=%d:v=1:a=1[vc][ac];[ac]afade=t=out:st=%g:d=0.8[a];", len(clips), end-0.8)
	fmt.Fprintf(&b, "[vc]fade=t=out:st=%g:d=0.6,format=yuv420p[v]", end-0.6)
	return b.String()
}

// Reel cuts the Discord clip out of the full-quality walkthrough (in: make video's video/full.mp4) into out: two-pass H.264 at the bit rate that fills
// DiscordBytes, capped at 2.5 Mbit/s.
func Reel(in, out string, clips []Clip) error {
	if err := CheckReel(clips); err != nil {
		return err
	}
	kbps := min(2500, int((DiscordBytes*8*0.94/Length(clips)-reelAudio)/1000))
	log := filepath.Join(filepath.Dir(out), "reel2pass")
	ff := func(args ...string) error {
		cmd := exec.CommandContext(context.Background(), "ffmpeg", append([]string{"-y", "-loglevel", "error", "-i", in}, args...)...) //nolint:gosec // a fixed program with this package's own arguments
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	vid := []string{"-c:v", "libx264", "-preset", "medium", "-b:v", fmt.Sprintf("%dk", kbps), "-passlogfile", log}
	// both passes run the same graph (audio included), so the encoder sees the same frames in each
	graph := []string{"-filter_complex", reelFilter(clips), "-map", "[v]", "-map", "[a]", "-c:a", "aac", "-b:a", strconv.Itoa(reelAudio)}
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
	fmt.Printf("%s: %.1f s, %.1f MB\n", out, Length(clips), float64(st.Size())/1e6)
	return nil
}
