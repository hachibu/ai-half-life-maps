---
title: Texture every side of a building players can see, not only its front: render the row from the alleys and from above
area: geometry
tags: [venicecanal]
source: venicecanal buildings whose alley-facing sides were blank plaster (the human noticed; no check can)
---

## What happened

Venice Canal's palazzi had windows, shutters and a texture only on the face towards the canal. Their ends, which line
the alleys and show above the quays, were slabs of plain plaster, so some buildings looked like they had no sides.
The map's own views all looked at the fronts, so every check and every screenshot passed.

## Why

The facade was built as a separate wall and given its own texture, while the building's body (a big block behind it)
kept the default one. Nothing checks how a face looks, and the preview views were chosen to show the front.

## Rule

- When a building gets a facade, give every other face a player can see (ends facing alleys, backs facing open
  ground) a texture of the same family: the same texture tiled round the sides is enough (`endSkin` in
  maps/venicecanal/row.go).
- Look at each new structure from the side and from above before pushing (a throwaway views JSON for
  `build/bin/render views` is enough), not only through the views you add to the map.
