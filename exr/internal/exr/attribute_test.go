package exr_test

import (
	"bytes"
	"io"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("Attribute", func() {

	Describe("AttributeName", func() {
		DescribeTable("constants match the names in the EXR specification",
			func(name exr.AttributeName, expected string) {
				Expect(string(name)).To(Equal(expected))
			},
			Entry("channels", exr.AttributeNameChannels, "channels"),
			Entry("compression", exr.AttributeNameCompression, "compression"),
			Entry("dataWindow", exr.AttributeNameDataWindow, "dataWindow"),
			Entry("displayWindow", exr.AttributeNameDisplayWindow, "displayWindow"),
			Entry("lineOrder", exr.AttributeNameLineOrder, "lineOrder"),
			Entry("pixelAspectRatio", exr.AttributeNamePixelAspectRatio, "pixelAspectRatio"),
			Entry("screenWindowCenter", exr.AttributeNameScreenWindowCenter, "screenWindowCenter"),
			Entry("screenWindowWidth", exr.AttributeNameScreenWindowWidth, "screenWindowWidth"),
		)
	})

	Describe("ReadAttributeName", func() {
		var (
			in   *bytes.Reader
			name exr.AttributeName
			err  error
		)

		JustBeforeEach(func() {
			name = "unchanged"
			err = exr.ReadAttributeName(in, &name)
		})

		When("the input holds a terminated name followed by more data", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte("dataWindow\x00box2i\x00"))
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the name without the terminator", func() {
				Expect(name).To(Equal(exr.AttributeNameDataWindow))
			})

			It("consumes the terminator and nothing past it", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(string(rest)).To(Equal("box2i\x00"))
			})
		})

		When("the input starts with a null byte", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte("\x00channels\x00"))
			})

			It("reads an empty name, which marks the end of the header", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(name).To(BeEmpty())
			})

			It("consumes only the null byte", func() {
				Expect(in.Len()).To(Equal(len("channels\x00")))
			})
		})

		When("the name is not one of the known constants", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte("owner\x00"))
			})

			It("reads it as is", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(name).To(Equal(exr.AttributeName("owner")))
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns an error", func() {
				Expect(err).To(HaveOccurred())
			})
		})

		When("the input ends before the terminator", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte("channels"))
			})

			It("returns an error", func() {
				Expect(err).To(HaveOccurred())
			})

			It("leaves the target unchanged", func() {
				Expect(name).To(Equal(exr.AttributeName("unchanged")))
			})
		})
	})

	Describe("AttributeType", func() {
		DescribeTable("constants match the type names in the EXR specification",
			func(attributeType exr.AttributeType, expected string) {
				Expect(string(attributeType)).To(Equal(expected))
			},
			Entry("chlist", exr.AttributeTypeChannelList, "chlist"),
			Entry("compression", exr.AttributeTypeCompression, "compression"),
			Entry("box2i", exr.AttributeTypeBox2i, "box2i"),
			Entry("lineOrder", exr.AttributeTypeLineOrder, "lineOrder"),
			Entry("float", exr.AttributeTypeFloat, "float"),
			Entry("v2f", exr.AttributeTypeV2f, "v2f"),
		)
	})

	Describe("ReadAttributeType", func() {
		var (
			in            *bytes.Reader
			attributeType exr.AttributeType
			err           error
		)

		JustBeforeEach(func() {
			attributeType = "unchanged"
			err = exr.ReadAttributeType(in, &attributeType)
		})

		When("the input holds a terminated type followed by the attribute size", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte("box2i\x00\x10\x00\x00\x00"))
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the type without the terminator", func() {
				Expect(attributeType).To(Equal(exr.AttributeTypeBox2i))
			})

			It("consumes the terminator and nothing past it", func() {
				Expect(in.Len()).To(Equal(4))
			})
		})

		When("the type is not one of the known constants", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte("timecode\x00"))
			})

			It("reads it as is", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(attributeType).To(Equal(exr.AttributeType("timecode")))
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns an error", func() {
				Expect(err).To(HaveOccurred())
			})
		})

		When("the input ends before the terminator", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte("box2i"))
			})

			It("returns an error", func() {
				Expect(err).To(HaveOccurred())
			})

			It("leaves the target unchanged", func() {
				Expect(attributeType).To(Equal(exr.AttributeType("unchanged")))
			})
		})
	})
})
