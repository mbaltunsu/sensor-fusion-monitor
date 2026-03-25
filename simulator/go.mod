module github.com/sensor-fusion/simulator

go 1.26.1

require (
	github.com/segmentio/kafka-go v0.4.50
	github.com/sensor-fusion/shared/types v0.0.0
)

require (
	github.com/klauspost/compress v1.15.9 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
)

replace github.com/sensor-fusion/shared/types => ../shared/types
