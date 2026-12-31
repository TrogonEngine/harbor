# Edit Harbor in Studio

From the Trogon workspace root run `go run ./harbor/studio`. Select **Padaria** in the hierarchy. Move it a small distance along Z and press **F5** to see the shop and its lamps move together. Press **F5** again to stop. **Ctrl+Z** undoes the edit. **Ctrl+S** saves the scene. Play uses a private snapshot of your current edits and discards changes made during play.

The scene view shows 27 transform markers. Play builds the game preview and renders the full street. The first frame can take time to compile. The game uses stable IDs in [harbor.scene](../project/scenes/harbor.scene). You can rename and reorder the markers. Keep them at the root and preserve their IDs.

| Select | Edit | Result in Play |
| --- | --- | --- |
| Ten buildings, including Café, Padaria, Fruit stand and Florist | Position, rotation and positive scale | Moves the shop group, its fixtures and market triggers. |
| Ten palms | Position, rotation and positive scale | Moves the palm and planter group. Walking collision follows the base. |
| Anchored sailboat | X and Z inside the bay | Moves the mooring. Waves drive the hull vertically. |
| West and East ridge brushes | X and Z for centre, Y for signed height in metres, X scale for radius | Raises or lowers terrain before erosion. |
| Camera 1 through Camera 4 | Position and rotation | Sets the ordered camera keys when the camera track is enabled. |

The street boundaries and overhead wiring stay in their authored layout. Large changes may leave gaps or put a trigger out of reach. Harbor generates its geometry in Go. Adding arbitrary scene objects does not add new geometry to this game.

## Lighting, time and performance

Open **Ctrl+. → Modules**, edit a page and choose **Apply**. Restart Play after applying changes.

- **Harbor · Day and weather** controls the time, day length, weather, fog, exposure, sun direction and fixture brightness. For a timelapse, enable **Run day cycle** and set **Day length** to 36 seconds.
- **Harbor · Coast and wind** sets the wind, waves, shore streaming radius, vegetation, GPU wake ripples and planar reflections. The default radius of three covers a seven-by-seven grid. Buildings stay resident. Ripples affect the rendered surface. The CPU swell and wake model drives buoyancy.
- **Harbor · Camera and quality** enables the four-key track, sets the spacing between keys and chooses a smooth transition or a cut at key three. Walking, turning, **V** or **B** takes over the camera. This page also controls quality, adaptive resolution, indirect light and automatic geometry simplification for light bounces.

To check wet paving, choose rainy weather and look down the street toward the bay. Under **Harbor · Camera and quality**, **Puddle reflections** controls how strongly the shopfronts and lamps appear in pools on the sidewalk. The default is 88%. Zero and the **Low** preset skip the reflection pass while retaining wet surfaces. Reflections fade as objects leave the screen. The ocean has a separate reflection setting.

Use **All platforms** for shared values. Select Linux, Windows or macOS to override quality, adaptive resolution, indirect lighting, shore detail, ripples and reflections. The launcher's `-target` selects the settings for both preview and export. The default is the host OS and architecture. Preview still uses the host's renderer. The video memory budget comes from **Rendering**.

In the standalone player, `-adaptive` requires a frame cap and GPU timing. The player includes indirect light in the GPU time budget. Capture and reference rendering use fixed resolution. The project enables indirect light, adaptive resolution and 1536-pixel planar reflections by default. The low quality preset skips the extra surface effects and caps reflections at 512 pixels. Disable indirect light separately for a lower GPU budget. GPU ripples and indirect light require Vulkan.

## Gameplay

Select **Café** and add the **Interactive light** preset under **Gameplay**. Use **Test graph**, **Interact** and **Step** to follow the branches on a paused copy. Stop the test. Press **F5** and approach the café in the game. The first market trigger sends the interaction to that graph. Continue to the fruit stand and florist for the other two triggers.

Harbor accepts gameplay graphs on shops and palms. Each graph has up to 32 forward-linked nodes and can change its group's transform and light intensity. Start and timer events work independently of the market triggers. A graph on a camera, mooring or brush prevents export.

## Export and verify

Stop Play and choose **Extensions → Export standalone game** to build the current edits in the background. Studio reports the result and writes a timestamped ZIP under `harbor/project/builds/`. The [command-line exporter](../README.md#edit-and-export) reads the saved project. ZIP export requires Python 3. Choose a fresh file name on each run.

```sh
go run ./harbor/studio -target linux-amd64 -export /tmp/Harbor.zip
unzip /tmp/Harbor.zip -d /tmp/harbor-release
/tmp/harbor-release/Harbor -check-stage
go run ./harbor/cmd/harborcheck -player /tmp/harbor-release/Harbor -out /tmp/harbor-check -width 640 -frames 10
```

Other targets are `windows-amd64` and `darwin-arm64`. Keep the executable beside its `assets` directory. The stage check runs without starting a graphics device. Running `go run ./harbor` alone starts the built-in scene.

The visual check renders the lane at 17:15, the café at midnight and the bay at 09:00. Each shot writes a PNG and JSON with memory in bytes, shore residency, indirect lighting work and frame timings in milliseconds. The first frame is excluded from timing. The last interval includes readback. Heap samples are taken without forcing garbage collection.

Use `-baseline /tmp/harbor-check` on a subsequent run with a new output folder and matching settings. A mean absolute channel error above 3 or more than 4% of pixels changing by over 16 levels fails the comparison. Without a baseline the check still rejects low contrast and reported memory overruns. Increase `-frames` and `-timeout` for longer runs. Use `-p99-ms` and `-vram-mib` to enforce hardware-specific limits. For one custom view, use `-metrics` with a fresh JSON path and a separate PNG output on the player.
