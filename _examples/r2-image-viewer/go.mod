module github.com/syumai/workers/_examples/r2-image-viewer-tinygo

go 1.22.0

toolchain go1.24.4

require (
	github.com/cdvelop/tinystring v0.8.1
	github.com/syumai/workers v0.0.0-00010101000000-000000000000
)

replace github.com/syumai/workers => ../../
