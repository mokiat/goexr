package exr

import (
	"bytes"
	"fmt"
	"io"

	"github.com/mokiat/gblob"
)

type Header struct {
	Channels      ChannelList
	Compression   Compression
	DataWindow    Box2i
	DisplayWindow Box2i
	LineOrder     LineOrder
}

func ReadHeader(in io.Reader, target *Header) error {
	reader := gblob.NewLittleEndianReader(in)

	for {
		var attributeName AttributeName
		if err := attributeName.ReadFrom(reader); err != nil {
			return fmt.Errorf("reading attribute name: %w", err)
		}
		if attributeName == "" {
			return nil
		}

		var attributeType AttributeType
		if err := attributeType.ReadFrom(reader); err != nil {
			return fmt.Errorf("reading attribute type: %w", err)
		}

		var attributeSize int32
		if err := Read(in, &attributeSize); err != nil {
			return fmt.Errorf("reading attribute size: %w", err)
		}

		// TODO: Consider using a limit reader and skipping for default case
		// to reduce memory usage.
		attributeValue := make([]byte, attributeSize)
		if err := Read(in, &attributeValue); err != nil {
			return fmt.Errorf("reading attribute value: %w", err)
		}

		attributeIn := gblob.NewLittleEndianReader(bytes.NewReader(attributeValue))

		switch attributeName {
		case AttributeNameChannels:
			if attributeType != AttributeTypeChannelList {
				return fmt.Errorf("incorrect channels attribute type %q", attributeType)
			}
			if err := target.Channels.ReadFrom(attributeIn); err != nil {
				return fmt.Errorf("reading channels: %w", err)
			}

		case AttributeNameCompression:
			if attributeType != AttributeTypeCompression {
				return fmt.Errorf("incorrect compression attribute type %q", attributeType)
			}
			if err := target.Compression.ReadFrom(attributeIn); err != nil {
				return fmt.Errorf("reading compression: %w", err)
			}

		case AttributeNameDataWindow:
			if attributeType != AttributeTypeBox2i {
				return fmt.Errorf("incorrect data window attribute type %q", attributeType)
			}
			if err := target.DataWindow.ReadFrom(attributeIn); err != nil {
				return fmt.Errorf("reading data window: %w", err)
			}

		case AttributeNameDisplayWindow:
			if attributeType != AttributeTypeBox2i {
				return fmt.Errorf("incorrect display window attribute type %q", attributeType)
			}
			if err := target.DisplayWindow.ReadFrom(attributeIn); err != nil {
				return fmt.Errorf("reading display window: %w", err)
			}

		case AttributeNameLineOrder:
			if attributeType != AttributeTypeLineOrder {
				return fmt.Errorf("incorrect line order attribute type %q", attributeType)
			}
			if err := target.LineOrder.ReadFrom(attributeIn); err != nil {
				return fmt.Errorf("reading line order: %w", err)
			}

		default:
			// Skip unknown / unnecessary attributes
		}
	}
}
