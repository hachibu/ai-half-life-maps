# A view, a route, a screenshot for the PR

- **View:** `view("name", eyeX, eyeY, eyeZ, targetX, targetY, targetZ)` in your feature (or `views.go`). Eye
  height is about 64 on the ground. `make test` fails if a camera is inside a wall. Run `make readme` after adding
  or removing one.
- **Route:** every new walkable area needs a route in `routes.go` (a list of points the walker follows); the test
  fails if it is blocked.
- **Look at it:** `make views MAP=x` writes `build/x/previews/<view>.png`.
- **Before and after:** run `make baseline MAP=x` before you edit (it copies the current previews), edit,
  `make views MAP=x`, then `make compare MAP=x` writes `build/compare_x.png`: before on the left, after on the
  right, for the 6 most changed views (or `VIEWS="a b"`). Put that image in your PR: CI posts no screenshots on PRs (main renders them after merge).
