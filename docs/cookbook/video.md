# The walkthrough video

`make video MAP=x` renders the full film, cuts the 30-second reel and checks it. Read
[the lesson](../lessons/2026-12-05-walkthrough-is-a-discord-reel.md) first.

- Give a new feature a shot in the film's key frames, and put its best moment in the `reel` clip list. The clips
  must add up to 30.0 s (`video check` says if not).
- Delete `build/<map>/video/chunk_*.mp4` before re-rendering a changed film
  ([lesson](../lessons/2026-11-28-video-render-resumes-chunks.md)).
- Frames are brightened automatically (`video.AutoExpose`); don't add your own gamma.
- `make video-check MAP=x` (also run by `make video`) fails if the reel isn't 30.0 s, has an extra stream, is over
  9.5 MB, or has more than 3% dark frames.
