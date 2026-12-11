package exr_test

import (
	"bytes"
	"compress/zlib"
	"io"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("Decompressor", func() {

	Describe("NopDecompressor", func() {
		var decompressor *exr.NopDecompressor

		BeforeEach(func() {
			decompressor = exr.NewNopDecompressor()
		})

		It("returns the input itself", func() {
			data := []byte{0x01, 0x02, 0x03}
			result, err := decompressor.Decompress(data)
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal([]byte{0x01, 0x02, 0x03}))
			Expect(&result[0]).To(BeIdenticalTo(&data[0]))
		})

		It("returns empty input unchanged", func() {
			result, err := decompressor.Decompress(nil)
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(BeEmpty())
		})
	})

	Describe("ZipDecompressor", func() {
		// zlibCompress returns data as a zlib stream.
		zlibCompress := func(data []byte) []byte {
			var buffer bytes.Buffer
			writer := zlib.NewWriter(&buffer)
			_, err := writer.Write(data)
			Expect(err).ToNot(HaveOccurred())
			Expect(writer.Close()).To(Succeed())
			return buffer.Bytes()
		}

		// zipEncode prepares data the way the OpenEXR reference encoder does
		// before zlib: bytes at even positions go to the first half and those
		// at odd positions to the second, then each byte is replaced by its
		// difference from the previous one, plus 128.
		zipEncode := func(data []byte) []byte {
			split := make([]byte, 0, len(data))
			for i := 0; i < len(data); i += 2 {
				split = append(split, data[i])
			}
			for i := 1; i < len(data); i += 2 {
				split = append(split, data[i])
			}
			encoded := make([]byte, len(split))
			for i := range split {
				if i == 0 {
					encoded[i] = split[i]
				} else {
					encoded[i] = split[i] - split[i-1] + 128
				}
			}
			return encoded
		}

		var decompressor *exr.ZipDecompressor

		BeforeEach(func() {
			decompressor = exr.NewZipDecompressor()
		})

		It("decodes data with an odd length", func() {
			// halves 01 03 05 | 02 04, as deltas from the previous byte
			encoded := []byte{0x01, 0x82, 0x82, 0x7D, 0x82}
			result, err := decompressor.Decompress(zlibCompress(encoded))
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal([]byte{0x01, 0x02, 0x03, 0x04, 0x05}))
		})

		It("decodes data with an even length", func() {
			// halves 0A 0C | 0B 0D, as deltas from the previous byte
			encoded := []byte{0x0A, 0x82, 0x7F, 0x82}
			result, err := decompressor.Decompress(zlibCompress(encoded))
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal([]byte{0x0A, 0x0B, 0x0C, 0x0D}))
		})

		It("wraps the predictor around at 256", func() {
			// FF followed by a delta of +1 (0x81) gives 00
			encoded := []byte{0xFF, 0x81}
			result, err := decompressor.Decompress(zlibCompress(encoded))
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal([]byte{0xFF, 0x00}))
		})

		It("decodes a single byte", func() {
			result, err := decompressor.Decompress(zlibCompress([]byte{0x42}))
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal([]byte{0x42}))
		})

		It("decodes an empty stream", func() {
			result, err := decompressor.Decompress(zlibCompress(nil))
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(BeEmpty())
		})

		It("reverses the reference encoding of longer data", func() {
			data := make([]byte, 1001)
			for i := range data {
				data[i] = byte(i*37 + i*i)
			}
			result, err := decompressor.Decompress(zlibCompress(zipEncode(data)))
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(data))
		})

		It("ignores data after the end of the stream", func() {
			compressed := append(zlibCompress([]byte{0x01, 0x81}), 0x63, 0x68)
			result, err := decompressor.Decompress(compressed)
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal([]byte{0x01, 0x02}))
		})

		It("leaves the input unchanged", func() {
			compressed := zlibCompress([]byte{0x01, 0x82, 0x82, 0x7D, 0x82})
			original := bytes.Clone(compressed)
			_, err := decompressor.Decompress(compressed)
			Expect(err).ToNot(HaveOccurred())
			Expect(compressed).To(Equal(original))
		})

		It("returns an error for empty input", func() {
			_, err := decompressor.Decompress(nil)
			Expect(err).To(MatchError(io.ErrUnexpectedEOF))
		})

		It("returns an error for an invalid zlib header", func() {
			_, err := decompressor.Decompress([]byte{0x00, 0x00, 0x00, 0x00})
			Expect(err).To(MatchError(zlib.ErrHeader))
		})

		It("returns an error for a truncated stream", func() {
			compressed := zlibCompress(bytes.Repeat([]byte{0x80}, 100))
			_, err := decompressor.Decompress(compressed[:len(compressed)-5])
			Expect(err).To(MatchError(io.ErrUnexpectedEOF))
		})

		It("returns an error for a wrong checksum", func() {
			compressed := zlibCompress([]byte{0x01, 0x82, 0x82})
			compressed[len(compressed)-1] ^= 0xFF
			_, err := decompressor.Decompress(compressed)
			Expect(err).To(MatchError(zlib.ErrChecksum))
		})
	})
})
