# Cookbook

How to add the usual things. Each recipe names the file to copy from, every place you must touch, and the check
that tells you it worked. Rules and the reasons behind them are in [../lessons](../lessons/README.md); where
things live is in [../CODEMAP.md](../CODEMAP.md).

| I want to add... | Recipe |
|---|---|
| anything new to JustinCon (start here) | [new-feature.md](new-feature.md) |
| a prop (garbage can, lamp, sign, snowman, bulbs) | [prop-model.md](prop-model.md) |
| something a player switches on and off or breaks | [toggle-entity.md](toggle-entity.md) |
| a texture, footsteps, a glowing texture | [texture.md](texture.md) |
| a view, a route, a screenshot for the PR | [view-route-compare.md](view-route-compare.md) |
| a change to the walkthrough video | [video.md](video.md) |

The loop for every recipe: edit, `make quick MAP=<map>` (about a minute), fix, repeat. Before pushing: `make lint`,
then `make build test views MAP=<map>` (full lighting) and look at the images.

A zone-based map (BattleAxe, `_template`) takes a `zone_<name>.go` instead of a feature file; see AGENTS.md.
