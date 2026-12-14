# JustinCon — Cloudburst

Cloudburst is a summer edition of JustinCon 2026 for Half-Life Deathmatch. The streets are wet, the clouds are low and the first storm arrives one minute into the match. The 24 starts and the routes to the underground LAN hall are unchanged.

Cloudburst uses `justincon_wx` for the map, sky, sounds, models and sprites. You can keep the snowy `justincon_2026` and Summer Storm (`justincon_rain`) installed alongside it.

## Play

1. Close Half-Life and unzip JustinCon-Cloudburst.zip.
2. Merge the included `valve` folder into your `Half-Life` folder. Keep its subfolders together. On macOS, choose Merge if prompted. Do not replace the existing game folder.
3. Choose **justincon_wx** in Create Server, or run `map justincon_wx` in the console.

The ZIP includes the compiled map, the multiplayer resource manifest, and all custom weather, sky, model and sound assets. The textures are embedded in the map. No weather plugin is required.

## Weather

Stand outside by Elite Comics or Justin’s blue house. The first minute has quiet wind, summer insects and still puddles. The rain starts lightly, then stronger gusts bring more drops at a steeper angle. Each shower has one brief outdoor lightning flash at its peak. The first one occurs around 1:30. A close thunderclap alternates with a more distant roll on the next storm.

| Time from map start | Rain | Lightning | Thunder delay |
| --- | --- | --- | --- |
| First shower | 1:00–2:04 | 1:30 | 1.25 seconds |
| Second shower | 3:00–3:56 | 3:28 | 2.9 seconds |
| Third shower | 5:00–6:04 | 5:33 | 1.25 seconds |
| Fourth shower | 7:04–8:00 | 7:30 | 2.9 seconds |

The eight-minute pattern repeats. Four minutes have rain and four are dry. Server ticks may shift individual cues slightly. The weather has no effect on player movement, damage, or the existing power event.

## Build from this branch

Start at the repository root with Go 1.25, Python 3.12, GNU Make, Git, CMake and a C++ compiler. The first build needs access to the Go modules and SDHLT. Install the two Python dependencies in a virtual environment.

```sh
python3 -m venv build/cloudburst-env
. build/cloudburst-env/bin/activate
python3 -m pip install -r variants/justincon_cloudburst/requirements.txt
python3 variants/justincon_cloudburst/build.py
```

The playable ZIP is `build/justincon_wx/JustinCon-Cloudburst.zip`. The same directory contains the editable MAP and WAD, the BSP and the check results. Add `--draft` for a faster build with reduced lighting quality in `build/justincon_wx_draft/`.

The script runs the JustinCon 2026 generator in a temporary directory. It uses the layout at commit `4c7daec`, applies the summer scenery in `summer/`, then adds the weather and audio in `weather/`. It needs no earlier map download. The separate build keeps the snow map, its build directory and the standard release process intact.

Before packaging, the script checks the rain models against roofs and the plane cabin. It also runs the repository checks for structure, placements, wiring, assets, routes, camera positions and gameplay. The ZIP contains only the game files and this README.

## Walkthrough

After a full build, run these commands from the repository root with FFmpeg and ffprobe on your path. The 30-second reel uses the compiled map, weather snapshots and sounds from the game.

```sh
python3 variants/justincon_cloudburst/video/reel.py
build/bin/ci videocheck build/justincon_wx/justincon_wx_demo.mp4
```
