package conv

import "github.com/ThreeDotsLabs/watermill/components/cqrs"

var JSONMarshaler = cqrs.JSONMarshaler{
	NewUUID:      nil,
	GenerateName: cqrs.StructName,
}
