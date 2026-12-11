# BattleAxe Combat League - Fight Night

A pay-per-view fight night in a packed stadium at night (a fictional promotion with invented fighters and
sponsors).

- **The walkout:** every player spawns in a locker room and walks to the cage.
  - Red corner: locker room behind the LED wall -> pyro stage -> runway. Two side doors, under red bars either
    side of the walkout door, also lead onto the stage.
  - Blue corner: locker room under the north stands -> tunnel -> arena floor. Two narrower side tunnels, framed
    in blue strips, also come out on the floor either side of the walkout tunnel.
  - Each fighter spawns in their own bay between full-height locker rows along the back wall, so no two spawns can
    see each other. The corner sign hangs over the walkout exit, facing the bays.
  - Each locker room has a shotgun and buckshot in the aisle, so nobody can camp a single door.
- **The octagon:** raised cage with a see-through fence, padded posts, a BCL logo canvas, and a gate on
  each side. Most weapons are inside.
- **The stadium:** lighting truss with spotlight beams, centre-hung jumbotron on cables from four light
  towers, press row, broadcast desk, camera crane, floor seats, lower bowl, concourse, and an upper deck
  reached by four corner stairways. The crowd is decoration (you can walk through it).
- **Footsteps:** the stage deck sounds like wood, the lit walkways like metal grating, catwalks like metal.

- **Fight-night events:**
  - **Walkout buttons:** each locker room has a lit WALKOUT button by its exit. Pressing it lines the
    runway (red) or walkway (blue) with flames for 7 s and strobes the corner's lights. The crowd roars, the
    floor shakes, and everyone sees "THE RED/BLUE CORNER IS WALKING OUT!" It works again after 20 s.
  - **Lock the cage:** press USE on a glowing LOCK CAGE button: on the pedestal beside either cage gate, or on
    the broadcast desk (the long desk on the north-east floor). The bell rings and both cage gates slide shut
    for 15 s. The gates rest open, tucked inside the fence.
  - **The jumbotron turns**, slowly, between its fixed logo base and the crown the light-tower cables hold.

Console: `map battleaxecombatleague`

## Build it

```
make build MAP=battleaxecombatleague && make test MAP=battleaxecombatleague
```
The playable zip lands in `build/battleaxecombatleague/battleaxecombatleague.zip`.

## Walkthrough

A 30 s reel, under Discord's 10 MB upload limit: the red corner presses WALKOUT and walks the flaming runway, the
cage gets locked behind them, a pass through the crowd and the upper deck. Releases don't include it; run
`make video MAP=battleaxecombatleague` to render the full-length film and cut the highlights (`reel` in
`video/main.go`) from it.
