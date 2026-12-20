module temp-mail/mail-service

go 1.25.14

require (
	github.com/emersion/go-smtp v0.24.0
	github.com/google/uuid v1.6.0
	github.com/segmentio/kafka-go v0.4.51
	go.yaml.in/yaml/v4 v4.0.0
	google.golang.org/grpc v1.77.0
	temp-mail/shared v0.0.0
)

require (
	github.com/emersion/go-sasl v0.0.0-20241020182733-b788ff22d5a6 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.27.3 // indirect
	github.com/klauspost/compress v1.15.9 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	golang.org/x/net v0.46.1-0.20251013234738-63d1a5100f82 // indirect
	golang.org/x/sys v0.37.0 // indirect
	golang.org/x/text v0.30.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20251022142026-3a174f9686a8 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20251022142026-3a174f9686a8 // indirect
	google.golang.org/protobuf v1.36.10 // indirect
)

replace temp-mail/shared => ../../pb
