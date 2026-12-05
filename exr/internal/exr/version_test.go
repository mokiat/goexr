package exr_test

import (
	"bytes"
	"io"

	"github.com/mokiat/gblob"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("Version", func() {

	Describe("ReadFrom", func() {
		var (
			in      *bytes.Reader
			version exr.Version
			err     error
		)

		JustBeforeEach(func() {
			version = exr.Version(-1)
			err = version.ReadFrom(gblob.NewLittleEndianReader(in))
		})

		When("the input holds a version field followed by more data", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x02, 0x02, 0x00, 0x00, 0x63, 0x68})
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads it in little-endian order", func() {
				Expect(version).To(Equal(exr.Version(0x00000202)))
			})

			It("consumes only the four bytes", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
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
				Expect(version).To(Equal(exr.Version(-1)))
			})
		})

		When("the input is shorter than four bytes", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x02, 0x02, 0x00})
			})

			It("returns io.ErrUnexpectedEOF", func() {
				Expect(err).To(MatchError(io.ErrUnexpectedEOF))
			})

			It("leaves the target unchanged", func() {
				Expect(version).To(Equal(exr.Version(-1)))
			})
		})
	})

	Describe("Number", func() {
		DescribeTable("returns the 8 least significant bits",
			func(version exr.Version, expected int) {
				Expect(version.Number()).To(Equal(expected))
			},
			Entry("plain version 2", exr.Version(0x00000002), 2),
			Entry("version 2 with flags", exr.Version(0x00001E02), 2),
			Entry("version 1", exr.Version(0x00000001), 1),
			Entry("highest version number", exr.Version(0x000000FF), 255),
			Entry("all bits set", exr.Version(-1), 255),
		)
	})

	Describe("IsSupported", func() {
		DescribeTable("checks the version number only",
			func(version exr.Version, expected bool) {
				Expect(version.IsSupported()).To(Equal(expected))
			},
			Entry("version 2", exr.Version(0x00000002), true),
			Entry("version 2 with flags", exr.Version(0x00001E02), true),
			Entry("version 1", exr.Version(0x00000001), false),
			Entry("version 3", exr.Version(0x00000003), false),
			Entry("flags only, version 0", exr.Version(0x00000200), false),
			Entry("version 1 with flags", exr.Version(0x00000201), false),
		)
	})

	Describe("HasFlag", func() {
		DescribeTable("detects the flags set in real version fields",
			func(version exr.Version, tiled, longName, nonImage, multipart bool) {
				Expect(version.HasFlag(exr.FlagTiled)).To(Equal(tiled))
				Expect(version.HasFlag(exr.FlagLongName)).To(Equal(longName))
				Expect(version.HasFlag(exr.FlagNonImage)).To(Equal(nonImage))
				Expect(version.HasFlag(exr.FlagMultipart)).To(Equal(multipart))
			},
			Entry("single-part scan line", exr.Version(0x00000002), false, false, false, false),
			Entry("single-part tiled", exr.Version(0x00000202), true, false, false, false),
			Entry("scan line with long names", exr.Version(0x00000402), false, true, false, false),
			Entry("single-part deep", exr.Version(0x00000802), false, false, true, false),
			Entry("multipart", exr.Version(0x00001002), false, false, false, true),
			Entry("multipart deep with long names", exr.Version(0x00001C02), false, true, true, true),
			Entry("reserved bit 8 only", exr.Version(0x00000102), false, false, false, false),
		)

		It("requires every bit of a combined flag", func() {
			combined := exr.FlagTiled | exr.FlagLongName
			Expect(exr.Version(0x00000602).HasFlag(combined)).To(BeTrue())
			Expect(exr.Version(0x00000202).HasFlag(combined)).To(BeFalse())
		})
	})
})
