package exr

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

// Decompressor restores the pixel data of a block that was compressed with
// one EXR compression method.
type Decompressor interface {

	// Decompress returns the uncompressed form of compressedData.
	// The result may share memory with compressedData.
	Decompress(compressedData []byte) ([]byte, error)
}

// NopDecompressor is a Decompressor for data that is not compressed.
type NopDecompressor struct{}

var _ Decompressor = (*NopDecompressor)(nil)

// NewNopDecompressor returns a new NopDecompressor.
func NewNopDecompressor() *NopDecompressor {
	return &NopDecompressor{}
}

// Decompress returns compressedData itself, without copying it.
func (d *NopDecompressor) Decompress(compressedData []byte) ([]byte, error) {
	return compressedData, nil
}

// ZipDecompressor is a Decompressor for CompressionZIPS and CompressionZIP,
// which differ only in how many scan lines form a block.
type ZipDecompressor struct{}

var _ Decompressor = (*ZipDecompressor)(nil)

// NewZipDecompressor returns a new ZipDecompressor.
func NewZipDecompressor() *ZipDecompressor {
	return &ZipDecompressor{}
}

// Decompress inflates the zlib stream in compressedData and then reverses
// the two steps that EXR applies before compressing: a delta predictor over
// consecutive bytes, and the split of the bytes into two halves, the first
// holding the bytes at even positions and the second those at odd positions.
//
// It returns an error if compressedData is not a complete and valid zlib
// stream. Any data after the end of the stream is ignored. The size of the
// output is not limited, so callers should check it against the size they
// expect.
func (d *ZipDecompressor) Decompress(compressedData []byte) ([]byte, error) {
	zlibIn, err := zlib.NewReader(bytes.NewReader(compressedData))
	if err != nil {
		return nil, fmt.Errorf("constructing zlib reader: %w", err)
	}
	uncompressedData, err := io.ReadAll(zlibIn)
	if err != nil {
		return nil, fmt.Errorf("reading zlib data: %w", err)
	}
	uncompressedDataSize := len(uncompressedData)
	if err := zlibIn.Close(); err != nil {
		return nil, fmt.Errorf("closing zlib reader: %w", err)
	}

	// reconstruct scalar
	for i := 1; i < uncompressedDataSize; i++ {
		v := int(uncompressedData[i-1]) + int(uncompressedData[i]) - 128
		uncompressedData[i] = byte(v)
	}

	// interleave scalar
	result := make([]byte, uncompressedDataSize)
	i1 := 0
	i2 := (uncompressedDataSize + 1) / 2
	j := 0
	for j < len(result) {
		result[j] = uncompressedData[i1]
		j++
		i1++

		if j >= len(result) {
			break
		}
		result[j] = uncompressedData[i2]
		j++
		i2++
	}

	return result, nil
}
