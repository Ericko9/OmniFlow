module github.com/Ericko9/OmniFlow/services/inventory-service

go 1.22

require (
	github.com/Ericko9/OmniFlow/packages/common-dto v0.0.0
	github.com/Ericko9/OmniFlow/packages/logger v0.0.0
)

replace (
	github.com/Ericko9/OmniFlow/packages/common-dto => ../../packages/common-dto
	github.com/Ericko9/OmniFlow/packages/logger => ../../packages/logger
)
