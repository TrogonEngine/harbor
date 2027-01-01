module github.com/trogonengine/harbor/studio

go 1.27.1

require (
	github.com/go-gl/mathgl v1.2.0
	github.com/qmuntal/gltf v0.29.0
	github.com/trogonengine/harbor v0.0.0
	github.com/trogonengine/trogon v0.7.2-0.20261231130017-d233d4d954ba
	golang.org/x/image v0.45.0
)

require (
	github.com/coregx/signals v0.1.1 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/gogpu/gpucontext v0.32.3 // indirect
	github.com/gogpu/gputypes v0.9.3 // indirect
	github.com/jfreymuth/oggvorbis v1.0.6 // indirect
	github.com/klauspost/compress v1.20.0 // indirect
	github.com/mlange-42/ark v0.8.3 // indirect
	github.com/trogonengine/audio v0.2.0-native.1 // indirect
	github.com/trogonengine/canvas v0.1.2-0.20261224125631-afc80b66bdf4 // indirect
	github.com/trogonengine/gpu v0.2.0-native.1 // indirect
	github.com/trogonengine/platform v0.57.0-native.1 // indirect
	github.com/trogonengine/shader v0.22.9-0.20261224184219-0667a3184d7b // indirect
	github.com/trogonengine/ui v0.0.0-20261224181037-f2d3c7070044 // indirect
	github.com/trogonengine/ui/style v0.0.0-20261224003109-4bb281aba238 // indirect
	golang.org/x/mod v0.38.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace github.com/trogonengine/harbor => ..

exclude github.com/go-webgpu/goffi v0.6.9

exclude (
	github.com/trogonengine/goffi v0.6.9-0.20261215015804-0008ff855f52
	github.com/trogonengine/goffi v0.6.9-0.20261216030932-c763cf27edd2
	github.com/trogonengine/goffi v0.6.9-0.20261221175308-7685795abdbd
)
