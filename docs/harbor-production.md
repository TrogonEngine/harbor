# Harbor · implementation and validation record

The tests use the same scene and the same output resolution. Numbers from an offline capture do not measure presentation on the monitor. A video encoded at 60 Hz does not measure performance either.

## Rendering at 1080p

The initial baseline was measured on Vulkan, GeForce RTX 3070 Ti, driver 620.85.02, 3,202 instances. The commands below run from the workspace root. The results include simulation work, preparation, waiting for the GPU and the final readback. The first frame is left out of the statistics. Percentiles use the nearest-rank method.

```sh
GOD3_GFX_BACKEND=vulkan go run ./harbor -view timelapse -frames 2161 -out /tmp/harbor-day.png
GOD3_GFX_BACKEND=vulkan go run ./harbor -view timelapse -frames 2161 -out /tmp/harbor-gi.png -gi
GOD3_GFX_BACKEND=vulkan go run ./harbor -view timelapse -frames 49 -profile -out /tmp/harbor-profile.png
GOD3_GFX_BACKEND=vulkan go run ./harbor -timelapse -duration 36s
```

| Intermediate measurement | Frames | Mean FPS | p50 ms | p95 ms | p99 ms | Maximum ms |
|---|---:|---:|---:|---:|---:|---:|
| Initial, MSAA 4×, day | 360 | 43.2 | 11.92 | 51.71 | 59.34 | 61.55 |
| Per-submission wait, MSAA 4× | 360 | 47.6 | 20.52 | 29.67 | 32.43 | 62.77 |
| Per-submission wait, TAA | 360 | 78.5 | 11.78 | 18.96 | 19.88 | 35.46 |
| Reflection, wind and wave updates, day | 360 | 89.6 | 11.30 | 14.06 | 15.09 | 34.83 |
| Same version, walk | 360 | 95.8 | 10.77 | 12.29 | 12.88 | 21.82 |
| Full day, default | 2160 | 91.0 | 11.28 | 14.20 | 14.79 | 34.51 |
| Full day, simplified GI | 2160 | 77.5 | 12.83 | 15.56 | 16.99 | 42.62 |

In the long windowless cycle, 1 interval exceeded 16.67 ms in the default mode and 44 exceeded the limit with GI. The maximum includes draining the queue and the final image copy. Simulation and extraction time fell from 5.221 to 2.186 ms in the 48-frame profile. In the same sample the GPU went from 12.437 to 4.294 ms on opaques and from 3.084 to 2.726 ms on shadows. Synchronous timestamp readback serializes work. Use the profile to compare stages, without adding up their averages to estimate FPS.

The first Xvfb virtual window, without DRI3, reached 19.8 extractions/s. The first Wayland test with the compositor wait reached 46.9 extractions/s. Later measurements use intervals between presentation returns, which can still differ from the physical scanout on the monitor.

### Implementation

- The device waits for the index of the oldest required submission through a timeline semaphore on Vulkan. Backends without support use the full barrier.
- The default mode uses TAA with persistent identification of hull, sails and canopies, native resolution and 8× AF. Only clouds and fog use reconstruction at half resolution per axis. The `-reference` mode uses MSAA 4×, the full atmosphere and 256 px cubes.
- `Environment.SkyRefreshFrames` limits the convolution of the animated procedural sky. The visible sky is still evaluated every frame. The street uses a 128 px probe every 11 frames during the cycle. HDR changes, explicit requests and pauses take priority.
- Rigid LOD changes invalidate the affected volumes. `WindShadowFrames` allows the wind on stationary foliage to be deferred for local lights. In Harbor the maximum delay is one frame. The sun and transform changes take priority.
- `OceanConfig.Workers` splits independent rows of the mesh. The seabed and waterline functions must accept concurrent execution. GPU writes happen on the render thread.

## Global illumination and reflections

The `-gi` mode computes two segments per ray, with 24 rays and up to 16 probe updates per frame. Harbor supplies 132 simplified instances in `FramePacket.GIProxies`, including the moving volumes of the two hulls. Visible meshes, direct shadows and planar reflections stay detailed. Fabrics and small objects do not take part in the simplified calculation. Indirect lighting is slow to react to fast changes. Use `-gi -reference` to trace the full scene with 32 rays and 32 updates. The capture waits for the initial grid. An empty proxy list uses the original geometry.

## Harbor with the coast and the 2K materials

Before the final shadow adjustment, the scene already had 3,566 instances in this framing and 49 resident cells. The street camera stays fixed in `-view timelapse`. The walk uses `-view lane -frames 721`, without setting the hour. The GPU, driver, resolution and measurement method are those of the first table. The simulation period is 1/60 s per frame in the captures. The processing rate measures wall-clock time. Video recording does one readback per frame and is left out of the performance tests.

| Windowless scene | Mean FPS | p50 ms | p95 ms | p99 ms | Maximum ms | Above 16.67 ms |
|---|---:|---:|---:|---:|---:|---:|
| Whole day, default | 95.9 | 10.66 | 13.53 | 14.32 | 32.88 | 1 / 2,160 |
| Whole day with GI | 80.7 | 12.38 | 15.28 | 16.91 | 41.59 | 30 / 2,160 |
| Walk | 96.9 | 10.51 | 12.09 | 14.09 | 23.56 | 2 / 720 |

The separate 48-frame profile measured 2.482 ms of CPU to simulate and assemble the scene, 0.798 ms to encode the shadows and 1.874 ms of GPU to draw them. The GPU spent 4.458 ms on opaques, 1.333 ms on ambient occlusion and 1.306 ms on the tone mapping pass. Submission waits in the ordinary run were 5.30 ms per frame for the day and 6.62 ms with GI. These waits overlap with GPU work.

Rotating the canopy around a fixed point lets a local light's shadow wait until the next frame. The bounds of both the previous and the new position enter the test. A trunk translation, an opacity change, a light change or the sun shadow is updated immediately. This reduced the pages drawn from 97,089 to 65,272 and raised the pages reused from 15,231 to 47,048 in the same cycle. The sky and the street added up to 320 filtered cubes. The periodic street update can be delayed by one frame to avoid coinciding with the sky filtering.

### Presentation with the first shadow fix

On Wayland, Harbor's continuous window lets the presentation queue control image acquisition. The 60 FPS cap waits after drawing, before presentation. The moving clock title now updates at most five times per second. The light cycle still advances every frame. Use `-fps 0` to remove the cap, `-vsync -fps 0` to follow the monitor and `-swapchain-pacing=false` to restore the compositor wait. Without VSync, tearing can occur on surfaces that allow immediate presentation.

The [36 s window of the first fix](../../output/harbor/production/measurements/final-window.log) measured 2,160 presentations and **60.0 FPS** with VSync off and without the optional GI. The median interval was 16.67 ms, p95 was 16.74 ms and p99 was 16.82 ms. Only interval no. 3 exceeded 25 ms, at 36.20 ms. In that frame, 31.93 ms elapsed until the surface image was received, including the update and the simulation. Drawing and the limiter added up to 4.16 ms. The presentation return and the events took 0.10 ms. After the first second the maximum was 17.41 ms. With the fixed cap, oscillations of hundredths of a millisecond count as exceeding 16.67 ms. That is why we also record the percentiles and the delays above 25 ms.

Results varied between runs on the same machine. The [previous run](../../output/harbor/production/measurements/paced-window.log) reached 59.6 FPS, with a p99 of 20.25 ms and 11 intervals above 25 ms. During development, other cycles with the same cap reached [58.0](../../output/harbor/production/measurements/production-60.log) and [60.0 FPS](../../output/harbor/production/measurements/steady.log). Other renders and tests were also running on the computer for part of the period. The variation was not attributed to a single cause. The measurement uses the start of the next update as an upper bound for the moment the presentation returns. The real scanout frequency of the screen was not measured.

The [48-frame profile](../../output/harbor/production/measurements/production-profile.log) measured 2.063 ms of CPU for simulation and assembly and 0.800 ms for shadow encoding. On the GPU it was 4.529 ms for opaques, 1.945 ms for shadows, 1.344 ms for ambient occlusion and 1.325 ms for tone mapping. The time queries were synchronous, in a separate run.

### Windowless performance with the first fix

The table uses the same build as the windowed run above. The day includes every phase of the sky, the rain and the lamps. The game keeps the cap of 60 only in the window. The walk is a separate scenario of 720 intervals.

| Scenario | Mean FPS | p50 ms | p95 ms | p99 ms | Maximum ms | Above 16.67 ms |
|---|---:|---:|---:|---:|---:|---:|
| [Day](../../output/harbor/production/measurements/paced-day.log) | 92.3 | 11.05 | 13.93 | 14.72 | 38.65 | 1 / 2,160 |
| [Day with GI](../../output/harbor/production/measurements/paced-gi.log) | 79.7 | 12.59 | 15.25 | 16.97 | 44.32 | 27 / 2,160 |
| [Walk](../../output/harbor/production/measurements/paced-lane.log) | 95.8 | 10.79 | 12.13 | 12.75 | 23.76 | 1 / 720 |

The day used 3,566 instances in the last framing, 49 cells, 320 filtered cubes and 47,051 reused shadow pages. GI stays optional because its p99 exceeded 16.67 ms and fast sky changes exceed the probe budget. There were slower runs with other work in parallel, including [73.7 FPS for the day](../../output/harbor/production/measurements/production-day.log) and [63.2 FPS with GI](../../output/harbor/production/measurements/production-gi.log).

### Facade shadows in the first fix

The dot pattern appeared with the sun shadow isolated. The blocker search of the soft shadow filter (PCSS) compared the center depth with neighboring samples even on slanted surfaces. A wall could count as blocking itself. The rotation of the twelve-sample disk varied between pixels and printed a visible texture in the penumbra.

In the game profile, the shader projects the surface plane into the cascade map. The search and the filter correct the depth of each sample with the local slope. With temporal history, pixels share the disk rotation in each of the eight phases. Ambient occlusion uses bilinear interpolation and varies the direction with the vertical offset of the projection. The cascades overlap at the transitions. The output resolution stays at 1920 × 1080.

On Vulkan, the slanted plane test without blockers measured a maximum error of zero. For the real scene, at each wall pixel (x from 1545 to 1599, y from 215 to 277), the test subtracts the mean of the four immediate neighbors. At frame 40, the root mean square of these luminance residuals fell from **7.49 to 3.05** (59%). The standard deviation of luminance in the same region rose from 44.44 to 46.18. This local measure includes the wall texture itself. The `raw` control swaps the whole filter set, including ambient occlusion. The total difference cannot be attributed to a single calculation.

In the [extended Vulkan test](../../output/harbor/production/measurements/vulkan-motion.log) I discarded the first 24 frames and measured the next 56. Spatial grain fell from **7.51 to 3.20** (57%). The mean absolute luminance difference between frames rose from 0.349 to 0.655 on the 0 to 255 scale. The alternative with a fixed disk reduced this difference to 0.222 and left more grain, with a spatial residual of 4.35. Rotating the disk over a 45° arc produced values of 0.642 and 3.55. I kept the full turn because it gave the lowest spatial residual with a mean variation below one level per frame. See the [variant data](../../output/harbor/production/measurements/variations.log). The first version of the test required a spatial reduction of at least 25%, 90% of the contrast preserved and a mean difference between frames of up to 1.25.

```sh
GOD3_GFX_BACKEND=vulkan go run ./harbor -view cafe -hour 10 -dry -calm -frames 40 -shadow-view raw -out /tmp/cafe-raw.png
GOD3_GFX_BACKEND=vulkan go run ./harbor -view cafe -hour 10 -dry -calm -frames 40 -shadow-view all -out /tmp/cafe-all.png
GOD3_GFX_BACKEND=vulkan go test -p 1 ./render ./harbor/game -run '^Test(ObliqueReceiver|VulkanHarborShadowNoise)$' -count=1 -v
```

To isolate the sources, replace `all` with `sun`, `sun-contact`, `local`, `ao` or `none`. The light stays on in every mode. Open the [interactive comparison](../../output/harbor/production/comparar.html) to examine the facade and the sign with the local captures.

### Current stability of moving shadows

The disk rotation could favor one side of a narrow leaf on each frame. Now the first set of 12 samples drives two independent decisions in the sun's soft shadows, in the game profile with valid temporal history.

1. If some samples find blockers and others pass freely, the search also evaluates the opposite positions. The mean depth estimate takes into account the number of blockers on each side.
2. If the filtered visibility is between zero and one, the filter combines both sides with equal weights. Regions of uniform visibility skip the second set of reads.

Temporal reconstruction also now discards history gradually when a still pixel crosses the color change threshold. The decision uses the intensity of the change and the fraction of it that appears in the neighborhood mean. Strong changes, or changes that are coherent over the whole area, still get an immediate response. The emissive edge test checks the exact frame in which the light changes.

The [comparison video](../../output/harbor/production/sombras.mp4) shows the first fix on the left and the new one on the right. The upper detail is magnified 3×. The lower row amplifies by 8× the absolute brightness difference between consecutive images. Each time of day repeats the same 96 frames three times at 60 Hz. The video was encoded after the measurements.

In the [comparison of the two versions](../../output/harbor/production/measurements/shadow/comparison.log), I used 120 frames per camera with `-dry -calm`, discarding the first 24. I computed luminance on the original frames, before lossy compression. The variation column measures the mean absolute difference between frames. Jumps count differences greater than 8 levels at the same pixel, as a percentage of all comparisons.

| Region and time | Variation before → now | Jumps before → now | RMS grain before → now |
|---|---:|---:|---:|
| Palm tree shadow, 10:00 | 0.656 → 0.283 | 0.717% → 0.003% | 3.200 → 2.962 |
| Palm tree shadow, 15:00 | 1.111 → 0.336 | 2.609% → 0.029% | 2.310 → 2.467 |
| Padaria, 17:15 | 0.271 → 0.263 | 0.018% → 0.000% | 7.895 → 7.869 |
| Padaria, 20:00 | 0.322 → 0.296 | 0.063% → 0.022% | 8.853 → 8.713 |

On the wall, the variation fell 57% in the morning and 70% in the afternoon. Spatial grain rose about 7% in the afternoon sample. In the larger facade region, the variation fell from 0.660 to 0.400 at 10:00 and from 0.507 to 0.303 at 15:00. Some jumps remain, especially on the sign at night. The grain measure includes the surface texture.

The [Vulkan test](../../output/harbor/production/measurements/shadow/check-vk.log) uses 56 frames after warm-up and requires a mean variation of up to 0.55 and at most 0.2% of jumps in the shadow at both times. It keeps the contrast and grain test against the reference at 10:00. The Padaria tests also check the largest jump per pixel at 17:15.

#### Performance with both fixes

On Vulkan with the RTX 3070 Ti, at 1920 × 1080, a 60 FPS cap, VSync off and without the optional GI, the same executable went through two 36-second windowed cycles. The table measures presentation intervals from the moment the scene opens.

| Cycle | Mean FPS | p95 ms | p99 ms | Maximum ms | Above 25 ms |
|---|---:|---:|---:|---:|---:|
| [First](../../output/harbor/production/measurements/shadow/harbor-window.log) | 57.8 | 23.54 | 26.85 | 33.59 | 43 |
| [Repeat](../../output/harbor/production/measurements/shadow/repeat-window.log) | 60.0 | 16.74 | 16.83 | 17.57 | 0 |

There was parallel work in the project, including the automatic camera and the market recordings. The current executable includes the camera and window opening changes. [GPU utilization before the repeat](../../output/harbor/production/measurements/shadow/gpu-before.log) ranged from 55% to 73%. The tests do not isolate the cost of each change, nor do they demonstrate the cause of the performance difference. Windowless, the [day](../../output/harbor/production/measurements/shadow/harbor-day.log) reached 75.9 FPS and the [walk](../../output/harbor/production/measurements/shadow/harbor-lane.log) reached 94.5 FPS. The [separate profile](../../output/harbor/production/measurements/shadow/harbor-profile.log) includes CPU and GPU times.

### Stability of the Padaria sign

The bracket and the faces in `hangingSign` have fixed transforms. With the camera still at 17:15, the apparent displacement of the letters repeated the eight-sample TAA cycle, even without rain. The current sample still contained the projection offset when the shader compared its colors with the history. At the edges, part of the difference was interpreted as a lighting change.

Native resolution now estimates the pixel center from the nine values already used to measure color variation. The quadratic interpolation has local bounds. A neighborhood test keeps the history on a stable edge and allows a light source to be turned off without leaving a trail. The upscaling path already delivered centered samples.

In the lettering region at 1080p (x from 1449 to 1547, y from 363 to 404), I estimated the translation by least squares over the gradient of the temporal median, including luminance gain and offset. Without rain, the estimated amplitude fell from 0.55 × 0.54 px to 0.015 × 0.015 px. With rain, the initial measurement was 0.54 × 0.53 px. The larger region with the frame still has some variation at the edges. The permanent test uses 24 warm-up frames and 24 observation frames. It checks the maximum mean difference between frames and the minimum contrast in luminance levels from 0 to 255. The first fix measured 0.335 and 42.62. The current version measured 0.312 and 42.61, with limits of 1.25 and 25. The largest individual jump was 4.06 levels, below the limit of 20.

```sh
GOD3_GFX_BACKEND=vulkan go test ./harbor/game -run TestVulkanPadariaStability -v -count=1
```

The [Padaria video](../../output/harbor/production/padaria.mp4) repeats the 96 measured frames three times at 4× magnification. In the [measurement](../../output/harbor/production/measurements/lettering.log) the larger region, including the frame, went from 0.608 × 0.504 px to 0.065 × 0.140 px. The displacement estimated in an image includes lighting changes.

### Materials, terrain and weather

- [Maps and licences](../game/art/scans/README.md) document the three surfaces. `surfaces.Import` accepts a file system, color, normal, height, roughness and optional metal. Filtering renormalizes the normals and folds the slope variance into the roughness. The Studio importer exports the three base maps and the metadata to the project's texture build process.
- `landform.Erode` redistributes material on steep slopes, with fixed borders. `landform.Scatter.Cell` uses height, slope and a persistent seed. Harbor keeps a region of 7 × 7 cells of 16 m for low vegetation and rocks. Distant vegetation still uses cutouts. The buildings and the main palm trees stay resident.
- `render.NewAsyncCells` limits generator concurrency. Cancelling a read prevents its result from affecting a later request for the same cell. Close the stream and then the source to wait for the workers. See [streaming](../../render/docs/world-stream.md).
- Fog and clouds use the atmosphere history. Exposure, density, cloud shadow and lamp intensity follow the time of day. Image reconstruction preserves the frame resolution and applies the sharpness configured by Harbor.
- `OceanFrame.Calm` goes from zero to one. Calm attenuates the short waves in the displacement, the normals and the reflection. The long waves keep their phase and the wakes depend on the hull speed. The moored boat keeps rocking. The planar reflection uses the geometry flagged in the scene.

## Physics and use in the game

The [dock example](../../physics/example_dock_test.go) uses the physics plugin with a cart, a load and the water under the dock. The body receives tire force only when there is ground under the suspension. An impact above the limit splits the crate into three bodies, and the floats receive force while submerged. Run the example with `go test -v ./physics -run '^Example_dock$'`. The [module instructions](../../physics/README.md) describe the units and the integration order.

In Harbor, the distant sailboat follows the direction of the channel. Its speed comes from `marine.Rig.Step`, with apparent wind, sail area and hull drag at 120 Hz. The pilot is still responsible for the heading. Propulsion is an aerodynamic approximation, without integrating all the forces on the sail mesh. The docked boat keeps rocking even in calm conditions. Each hull follows the height of the displaced mesh at four points. The wash uses the distance to the hull and the wake follows the stern.

The sails combine relative pressure, gravity, stretch, shear and bending constraints, lashings and capsule collision. Contact between particles serves small meshes. There is no general collision simulation between all fabric faces. Vehicles and fracture live in the physics module and in the example. Breaking acts on centered boxes, along one axis, and creates physical fragments. The application supplies the visible models. No vehicles, destructible obstacles or people were placed on the Harbor street.

## Studio tools

| Where to use it | Result |
|---|---|
| Project settings → Stage lighting → Outdoor lighting | Switches between the manual setting, overcast sky, midday, sunset, blue hour and lamplight. The preview profiles preserve the project's camera and shadows. |
| Project settings → Camera & floor → Surface weather | Previews the surface in its original state, damp, in the rain or covered in snow. The setting affects the 3D preview, without editing the scene components. |
| Inspector → Terrain | Woodland and Open land change roads, destinations and tree spacing in a single history operation. Manual control of the seed, block size and distances is still available. |
| Mesh → Paint props | Sets the brush radius and type. Trees require at least 1.8 m between candidates of the same stroke and a gentle slope. Shrubs and grass allow a higher density. Ctrl+Z removes the whole stroke. |
| GPU effects → Particle motion | Adjusts duration, vertical speed, acceleration, trail, depth collision and restitution on the emitter. The effect can be saved and reopened. |
| Viewport GPU passes | Shows the sum of the measured intervals, the measurement coverage, the most expensive stage, CPU encoding, shadow reuse and the pending probes. Without timestamps, it reports that they are unavailable. The sum is for diagnosis, without estimating the presentation rate. |

The command below generates an editable library inside a project. Replace the output folder with a new folder inside `assets`. The library contains three `.material` files, nine PNGs and their metadata. Publication only happens after all materials and references have been validated. An existing folder is preserved.

```sh
go run ./editor-src/cmd/finishes -scans harbor/game/art/scans -out /path/to/project/assets/harbor
```


## Verification and local files

From the workspace root, the commands below cover the modified modules. To reduce validation time, the final run of the main rendering package was split into six disjoint groups of the same test binary. Of the 490 top-level cases, 430 passed and 60 were skipped by the tests' own conditions. The other 29 packages with tests passed. The separate Vulkan suite ran 27 top-level cases on the GPU. The extended grain test and the Padaria test were repeated after it. The race tests were targeted at the new modules.

```sh
go test -timeout=12m ./gpu ./gogpu ./core/contracts/gfx ./physics/... ./editor-src/studio ./editor-src/cmd/finishes ./editor-src/project ./render/... ./harbor/... ./harbor/studio/...
go vet ./gpu ./gogpu ./core/contracts/gfx ./physics/... ./editor-src/studio ./editor-src/cmd/finishes ./editor-src/project ./render/... ./harbor/... ./harbor/studio/...
go test -race ./render ./render/landform ./render/surfaces ./physics/... -run 'Test(Async|OceanRow|OceanCalm|WindShadow|Scatter|Plant|Erosion|RigidPontoons|Vehicle|ImpactBreak|Cloth|SailPolar)' -count=1
GOD3_GFX_BACKEND=vulkan go test -p 1 ./render ./harbor/game ./editor-src/studio -run '^Test(ObliqueReceiver|Penumbra|AreaLightShadows|IndoorShadowContinuity|ShadowPresetSwitch|Temporal|Vulkan(Temporal|GIReceiver|Coast|MotionStream|GPUShadow|Shadow|VirtualShadow|OceanMirror|Padaria|HarborShadow|EffectsPanel))' -count=1 -v
```

The [local records](../../output/harbor/production/measurements/) include [modules](../../output/harbor/production/measurements/verified-suite.log), [Vulkan](../../output/harbor/production/measurements/complete-vk.log), six files `render-0.log` to `render-5.log` and [concurrency](../../output/harbor/production/measurements/race.log). The [bay](../../output/harbor/production/bay.mp4) has 720 frames and the [day cycle](../../output/harbor/production/day.mp4) has 2,160 frames. Both were recorded in 1080p at 60 frames per second. To run the local build on Linux, use `GOD3_GFX_BACKEND=vulkan ./output/harbor/production/harbor -timelapse`.
