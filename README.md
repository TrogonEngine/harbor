# Harbor

Walk down the rainy market street. Approach the café on the left, cross to the fruit stall on the right, then visit the florist on the left. The window and overhead lamp brighten as you approach each stop. After the third, the rain eases and the sun brightens over the quay.

The street has a 5.17 m central lane between curbs and two raised sidewalks. The player can move up to 4.33 m either side of the centreline, with clearance around ten round palm beds. The playable length is 29.38 m. The green channels and uplights mark the planters throughout the walk.

Use Go 1.27.1 with the current Trogon workspace. The game uses engine APIs developed in the local checkouts. From the workspace root run `go run ./harbor`, or run `go run .` from this repository. The commands below use the workspace root.

The [player](main.go) runs the [game](game) with its embedded art. It needs the core, physics, and rendering modules. The optional [Studio integration](studio) has its own Go module. Both programs read the same [stage data](stage).

## Controls

| Key | Action |
| --- | --- |
| W A S D | Walk |
| Left and right arrows | Turn |
| Up and down arrows | Look up or down |
| B | Follow the sailing boat from above its stern. Press again to return to the previous camera. |
| Space | Compare wet and dry surfaces before completing the walk |
| T | Switch from the original sunset to a running clock at 17:15. Press again for the original lighting. |
| G | Let the wind die down or bring it back. The boats keep moving in the swell. |
| P | Pause or resume the clock. Boats, waves and wind keep moving. |
| Comma / period | Step back or forward one hour and hold that time. |
| V | Cycle through the quay, bay, rig, palm canopy and your walking position. Moving or turning also returns to the player. |
| R | Restart the walk, camera and lighting |
| Escape | Quit |

## Edit and export

The [Studio guide](docs/studio.md) explains the 27 editable scene markers, gameplay graphs, per-platform graphics settings and visual checks.

Open the [project](project/trogon.project.json) in Studio. Play sends a snapshot of the current edits to a preview process. The command-line exporter reads the saved scene from disk.

```sh
go run ./harbor/studio
go run ./harbor/studio -export harbor.stage.json
go run ./harbor -stage harbor.stage.json -check-stage
go run ./harbor -stage harbor.stage.json
go run ./harbor/studio -export Harbor.zip
```

Choose a new output filename for each export. ZIP export uses the desktop packager from the Trogon tools module and Python 3. Use `-target windows-amd64` to choose another desktop target or `-packager PATH` to point to a local copy of `desktop.py`. Keep the unpacked executable and its `assets` directory together.

The launcher resolves the game source from the active Go workspace. Use `-game DIR` to select a trusted checkout, `-project DIR` to open another copy of the project, and `-scene FILE` to choose a scene within it.

```sh
go test ./harbor/... ./harbor/studio/...
go run ./harbor/cmd/harborcheck -player ./unpacked/Harbor -out ./captures
```

## Automatic walks

Use `-autowalk` to follow a capture route once in the live window. The player moves at 60 simulation ticks per second. The camera also samples the path between ticks when the display runs faster. The same shop triggers and plant contacts apply as on foot. Take over at any point with **WASD** or the arrow keys. **B** and **V** stop the walk and switch cameras. **R** returns to the start. At the end of a route you can keep exploring.

| Run from the workspace root | Route |
| --- | --- |
| `go run ./harbor -autowalk` | Follow the centre of the street for 12 seconds. |
| `go run ./harbor -autowalk -view market` | Visit the café, fruit stall and florist over 18 seconds. |
| `go run ./harbor -autowalk -view ferns -calm -dry -hour 9` | Brush past the first planter and step back over 6 seconds. |

Add `-duration 19s` to the market command to close the window after the walk and print presentation timings. The timer starts with the first submitted scene. For PNG and video output, omit `-autowalk`. Captures already use the route selected by `-view` and set its length with `-frames`.

## Time of day

Run `go run ./harbor -timelapse -view bay` for a 36-second day starting at 05:00. Use `-day-duration 2m` for a slower interactive cycle. Set a decimal hour from 0 up to 24 with `-hour 19.5` for 19:30, or combine it with `-timelapse` to start the clock there. The title bar shows the time. The ordinary walk starts at the original rainy sunset.

[daylight.go](game/daylight.go) drives the sky, shadows, moon, stars, water, low mist, cloud motion, exposure and light levels. The street dries after sunrise. Lamps brighten and a shower wets the pavement near sunset. Finishing the three shops still clears the rain. The sun and moon share a directional light with an artistic path over the bay.

## Walk through the ferns

Run `go run ./harbor -view ferns -calm -hour 9` and hold **W** to approach the first palm. Move sideways along the rim and step back. The nearest fronds bend away and spring back. The potted shrubs beside the shops use the same response. Press **G** to add wind or **R** to reset the camera and plants.

For a reproducible six-second pass, use `-view ferns -frames 360` in the streaming command below. [plants.go](game/plants.go) advances one spring per plant on the same 60 Hz clock as walking. [fern.go](game/fern.go) models the spines and folded leaflets. The material adds flutter independently of the spring. A fixed camera can observe the player without triggering contact.

## Wind and sailcloth

For a close view, run `go run ./harbor -view rig -hour 9.3`. Press **G** to ease the breeze in or out over 0.7 seconds. Use `-calm` to start with no local wind. The long swell continues. The short chop dies down with the wind and a moving boat coasts under drag. The wind also moves the pennants, palm crowns and leaves.

[wind.go](game/wind.go) samples the engine wind field. One boat swings at anchor. A pilot keeps the second boat in a safe channel. Its speed and wake follow the wind load and hull resistance integrated by the marine rig at 120 Hz. Each hull samples the surface at four points. The heading and tilt carry the rig, cabin lights and masthead lamp with the boat.

Run `go run ./harbor -view wake -hour 9.3` to watch the turn. A short wedge follows the stern. Four times a second, the pilot leaves a wave at the position of the stern. Each wave spreads from that point and fades over four seconds. The boat can turn or lose speed while the old waves continue to spread. Press **G** to watch it coast. Walking or turning returns you to the promenade.

[cloth.go](game/cloth.go) advances 120 points per sail at 120 Hz. An air load pushes on each panel according to the wind relative to the moving fabric. Gravity, inertia and constraints on stretch, shear and bending shape the cloth. Ties to the corners and leading edge limit stretch under gusts. The main attaches to the mast and the forward sail attaches to the forestay. [sail.go](game/sail.go) uses the same moving mesh for the woven panels, raised seams, shadows and planar reflection. [pennant.go](game/pennant.go) bends a separate strip along the local airflow.

The sail solver projects the free points out of the spars and separates nearby cloth particles. Propulsion uses an apparent-wind model at the mast. It does not integrate forces from every triangle or simulate unrestricted steering.

Use `-gi` for Vulkan indirect lighting with simplified geometry, 24 rays, two bounces and 16 probe updates per frame. Use `-reference -gi` to trace the full scene. Capture waits for the initial grid. Fast lighting changes can outrun either budget.

## Image quality

Harbor renders at native resolution, 1920 × 1080 by default. Temporal reconstruction follows moving rigs and foliage. Textures use 8× anisotropic filtering where supported. The half-resolution fog and cloud pass uses depth-aware reconstruction. The day cycle filters sky lighting at most every fourth frame and targets a street cube update every eleven frames, with one frame of slack to avoid coinciding with sky filtering. Use `-reference` for MSAA 4×, full-resolution atmosphere and full-rate 256 px probes.

The sun filter accounts for the slope of each receiving surface when testing nearby depths. With TAA, twelve taps rotate over eight projection phases. Where the search finds partial obstruction, a second set of opposite taps stabilizes the estimated blocker depth. At partly lit edges, the filter also averages visibility from both directions. Fully lit and fully shaded regions usually need only the first set. This refinement is limited to soft directional shadows with an active game preset and temporal history.

Temporal reconstruction compares the centred pixel to its history. A small change near a stationary edge gradually reduces the history weight. A large change or a light switching across the neighbourhood can still reset it immediately. The Vulkan tests check the same wall at 10:00 and 15:00, and individual flashes on the Padaria letters at 17:15.

Use `-view cafe -hour 10 -dry -calm -frames 40 -out /tmp/cafe.png` to inspect the upper wall. Add `-shadow-view raw` for the previous filter settings. Use `sun`, `sun-contact`, `ao`, `local` or `none` to isolate the contribution of each shadow source. The default is `all`.

Four 1280-pixel shadow cascades cover the first 56 metres of sunlit geometry. Local lights share 48 virtual shadow pages of 640 × 640 pixels. All 48 faces are in use. Ten two-sided storefront lights account for 20 faces. Four strings, seven downlights, four sign lamps, ten palm uplights and the three lanterns at the market stops use the remaining 28. The other seven doorway lanterns cast shorter pools of light without shadow maps. Ten warm point lights just outside the upstairs windows light the curtains, sills and balconies without using additional shadow pages. Each string shares one shadow cone for the pavement and uses fifteen short-range point lights for the wire, leaves and façades. Short-range fill around the planters and displays, the masthead lamps and the lighthouse do not reserve additional shadow pages. The street reflection probe refreshes after each shop brightens. The lights and shadows also affect drops and splashes.

- Use `-width 2560` for 1440p or `-width 3840` for 4K.
- Use `-aa fxaa -af 1` for the earlier, faster filtering settings. Use `-aa fxaa` on the software backend, which lacks multisampled depth.
- To tune the balance separately, `-af` accepts 1 through 16. Other games can set `render.Config.MaterialAnisotropy`. Its zero value leaves filtering unchanged.

## Captures and throughput

The window report includes the longest interval in the first second and a separate distribution for the rest of runs longer than two seconds. Multi-frame PNG reports identify the slowest frame before the final image readback, when available. They also show how much of the last interval went to waiting for the GPU and reading the image. The full distribution includes that interval.

See the [measurement log](docs/harbor-production.md). Add `-profile` to a multi-frame PNG capture for synchronous per-pass timings. For a live window use `-duration 36s` to measure presentation intervals. The window defaults to a 60 FPS cap with VSync off. Use `-fps 0` for uncapped rendering or `-vsync -fps 0` to follow the display. Use `-swapchain-pacing=false` to restore the additional compositor callback. The measurement covers presentation returns at the next update, including time spent processing events. Intervals above 25 ms get a separate breakdown.

On a Vulkan machine, run these commands from the workspace root.

```sh
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/harbor.png -width 1920 -frames 361
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/harbor-4k.png -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/cafe.png -view cafe
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/counter-4k.png -view counter -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/fruit-4k.png -view fruit -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/florist-4k.png -view florist -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/balcony-4k.png -view balcony -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/bread-4k.png -view bread -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/palms-4k.png -view palms -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/planter-4k.png -view planter -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/quay-4k.png -view quay -width 3840
GOD3_GFX_BACKEND=vulkan go run ./harbor -out output/harbor/bay-4k.png -view bay -width 3840
```

The first frame warms the pipelines. The PNG shows the final frame. Single stills with temporal AA accumulate eight offsets with the camera, time and simulation frozen. The timer covers the next 360 frames of a camera move down the lane, including final GPU readback. It excludes window presentation, initial compilation and PNG encoding. Use the default `-view lane` when comparing timings. Use `-view market` to follow the three-shop route. Other capture positions are `florist`, `balcony`, `bread`, `counter`, `fruit`, `cafe`, `bakery`, `palms`, `planter`, `quay` and `bay`. For a separate window check, use `-duration 10s` without `-out`.

Add `-dry` to capture the street with the same camera in dry weather. To record an unedited 12-second walk at 60 fps, pipe raw frames into FFmpeg. Streaming reads back every frame and disables benchmark output.

```sh
GOD3_GFX_BACKEND=vulkan go run ./harbor -out - -width 1920 -frames 720 | ffmpeg -f rawvideo -pixel_format rgba -video_size 1920x1080 -framerate 60 -i - -c:v libx264 -preset veryfast -crf 16 -pix_fmt yuv420p -movflags +faststart output/harbor/walk.mp4
```

With `-out`, a time-lapse covers one complete day in the requested number of frames. The end frame is excluded so the clock loops without a duplicate. Wind and water still advance at 60 Hz. The lane and quay cameras stay fixed with a clock. The market tour keeps moving. Replace `-view bay` with `-view lane` to record the street at the same times.

```sh
GOD3_GFX_BACKEND=vulkan go run ./harbor -view bay -timelapse -out - -frames 2160 | ffmpeg -f rawvideo -pixel_format rgba -video_size 1920x1080 -framerate 60 -i - -c:v libx264 -preset veryfast -crf 16 -g 60 -pix_fmt yuv420p -movflags +faststart output/harbor/day-bay.mp4
```

For the motion studies, replace `-view bay -timelapse` and the frame count with `-view rig -hour 9.3 -frames 720`, `-view bay -hour 10 -frames 720` or `-view canopy -hour 9.75 -frames 480`. Use separate output files. Add `-calm` to the rig capture for a matching calm-air recording.

## Art and geometry

- The [surface scans](game/art/scans/README.md) provide separate 2K albedo, roughness, normal and height maps for stone paving, weathered timber and rock. Use `-painted` to compare with the earlier materials.
- The [art directory](game/art) also holds eight original AI-generated PNGs embedded at build time. [materials.go](game/materials.go) isolates the four panels of each atlas before generating mipmaps, keeps source resolution and preserves foliage coverage. It derives height, normal and roughness maps from the paving and material samples. These approximate relief from brightness.
- [promenade.go](game/promenade.go) models flared roots and growth rings around a vertical axis. Twelve joints divide each stone rim. Ferns flank the green spotlight above the recessed light channel. Movement, collision and rendering share the same bed positions.
- [architecture.go](game/architecture.go) builds modeled display cases, panelled doors, pottery, signs and café furniture. Shops use a projected background on five interior surfaces behind glass. [displays.go](game/displays.go) adds 3D foreground props including fruit trays, cups, bottles and lights. Shops cannot be entered.
- [fixtures.go](game/fixtures.go) builds the bentwood chairs, brass lantern cages, rounded kerbs, cast drain covers and shutters. Each awning uses two meshes for the alternating cloth stripes. Its rain shelter follows the same curve as the fabric.
- [upstairs.go](game/upstairs.go) builds twenty window recesses with separate curtains, glass and timber frames. The interiors project the same room artwork at two brightness levels. Wrought iron rails support window boxes with metal straps.
- [florist.go](game/florist.go) builds five pails of cut flowers from three arrangements. Each arrangement uses one mesh for its stems, folded leaves, petals and pollen. [bakery.go](game/bakery.go) models the diagonal cuts and raised crust on the loaves.
- [detail.go](game/detail.go) generates a coarser index buffer for curved surfaces and measures the largest deviation at the midpoints of the simplified triangle edges. Rounded blocks switch to flat faces using the maximum corner displacement. The renderer chooses the lower level only when the projected error is below one pixel.
- [models.go](game/models.go) makes the turned profiles, post caps and shop merchandise. [scene.go](game/scene.go) uses a height query to stop rain at awnings, curbs, palm beds and mooring posts.
- [islands.go](game/islands.go) builds three coastal height fields with slope erosion. [shore_stream.go](game/shore_stream.go) generates the nearby ground cover and rocks asynchronously across 49 cells. The ocean samples them for depth, wave shoaling and shore foam. Slope, elevation and the same noise field determine both ground tint and canopy placement. The two nearby forests each use a single mesh of crossed leaf cutouts. The distant ridge uses only terrain colours.
- [coast.go](game/coast.go) places fractured shoreline rocks, palms, a lighthouse and two sailboats. Ropes hang in catenaries between the outer posts. The rails follow the curved gunwale, with fenders suspended outside the hull. The sails use seven panels with raised seams and UVs attached to the cloth. Four surface samples per hull drive pitch, roll and vertical motion. The masthead light follows the rig. A distance field sampled after wave displacement adds ripples and broken foam along the hull without changing buoyancy. A 1024 × 512 planar pass reflects the waterfront.
- The windows use rectangular area lights. The double-sided sails and leaves face the viewer for shading. A reduced weather exposure keeps standing water off the leaves.
- To record the market route, replace `-frames 720` with `-view market -frames 1080` in the streaming command and use `market.mp4` as the output filename. The camera uses the same proximity trigger as interactive play.
- For an eight-second approach to the quay, replace `-frames 720` in the streaming command with `-view quay -frames 480` and use `quay.mp4` as the output filename.
- For a stationary view of the boats and the moving reflections from the water's edge, use `-view bay -frames 480` and `bay.mp4`.
