package exr

import (
	"bytes"
	"fmt"
)

func ReadScanLineBlock(in *Input, dataWindow Box2i, compression Compression, decompressor Decompressor, dataChannels []PixelData) error {
	var yCoordinate int32
	if err := Read(in, &yCoordinate); err != nil {
		return fmt.Errorf("reading block y coordinate: %w", err)
	}

	var dataSize int32
	if err := Read(in, &dataSize); err != nil {
		return fmt.Errorf("reading block data size: %w", err)
	}

	data := make([]byte, dataSize)
	if err := in.ReadBytes(data); err != nil {
		return fmt.Errorf("reading block data: %w", err)
	}

	blockHeight := min(
		int32(compression.LineCount()),
		dataWindow.YMax-yCoordinate+1,
	)

	uncompressedSize := int32(0)
	for _, dataChannel := range dataChannels {
		uncompressedSize += dataChannel.LineSize()
	}
	uncompressedSize *= blockHeight

	if (compression != CompressionNone) && (uncompressedSize > dataSize) {
		var err error
		if data, err = decompressor.Decompress(data); err != nil {
			return fmt.Errorf("error decompressing block data: %w", err)
		}
	}

	dataReader := bytes.NewReader(data)
	for y := yCoordinate; y < yCoordinate+blockHeight; y++ {
		for _, dataChannel := range dataChannels {
			if err := dataChannel.ReadLine(dataReader, y); err != nil {
				return fmt.Errorf("error reading scan line: %w", err)
			}
		}
	}

	return nil
}
