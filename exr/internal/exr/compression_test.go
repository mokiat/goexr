package exr_test

import (
	"bytes"
	"io"

	"github.com/mokiat/gblob"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("Compression", func() {

	Describe("ReadFrom", func() {
		var (
			in          *bytes.Reader
			compression exr.Compression
			err         error
		)

		JustBeforeEach(func() {
			compression = exr.Compression(0xAA)
			err = compression.ReadFrom(gblob.NewLittleEndianReader(in))
		})

		When("the input holds a known compression followed by more data", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x03, 0x63, 0x68})
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the compression", func() {
				Expect(compression).To(Equal(exr.CompressionZIP))
			})

			It("consumes only one byte", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
			})
		})

		When("the input holds an unknown compression", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x08})
			})

			It("reads it without validating", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(compression).To(Equal(exr.Compression(8)))
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns io.EOF", func() {
				Expect(err).To(MatchError(io.EOF))
			})

			It("leaves the target unchanged", func() {
				Expect(compression).To(Equal(exr.Compression(0xAA)))
			})
		})
	})

	Describe("LineCount", func() {
		DescribeTable("returns the scan lines per block from the EXR specification",
			func(compression exr.Compression, expected int) {
				Expect(compression.LineCount()).To(Equal(expected))
			},
			Entry("NONE", exr.CompressionNone, 1),
			Entry("RLE", exr.CompressionRLE, 1),
			Entry("ZIPS", exr.CompressionZIPS, 1),
			Entry("ZIP", exr.CompressionZIP, 16),
			Entry("PIZ", exr.CompressionPIZ, 32),
			Entry("PXR24", exr.CompressionPXR24, 16),
			Entry("B44", exr.CompressionB44, 32),
			Entry("B44A", exr.CompressionB44A, 32),
		)

		It("panics for an unknown compression", func() {
			Expect(func() {
				exr.Compression(8).LineCount()
			}).To(PanicWith(MatchError("unknown compression type 8")))
		})
	})

	Describe("String", func() {
		DescribeTable("returns the name of the compression",
			func(compression exr.Compression, expected string) {
				Expect(compression.String()).To(Equal(expected))
			},
			Entry("NONE", exr.CompressionNone, "NONE"),
			Entry("RLE", exr.CompressionRLE, "RLE"),
			Entry("ZIPS", exr.CompressionZIPS, "ZIPS"),
			Entry("ZIP", exr.CompressionZIP, "ZIP"),
			Entry("PIZ", exr.CompressionPIZ, "PIZ"),
			Entry("PXR24", exr.CompressionPXR24, "PXR24"),
			Entry("B44", exr.CompressionB44, "B44"),
			Entry("B44A", exr.CompressionB44A, "B44A"),
			Entry("first unknown value", exr.Compression(8), "UNKNOWN(8)"),
			Entry("highest unknown value", exr.Compression(255), "UNKNOWN(255)"),
		)
	})
})
