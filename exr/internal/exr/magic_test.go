package exr_test

import (
	"bytes"
	"io"

	"github.com/mokiat/gblob"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("Magic", func() {

	Describe("ReadMagic", func() {
		var (
			in    *bytes.Reader
			magic exr.Magic
			err   error
		)

		JustBeforeEach(func() {
			magic = exr.Magic{0xAA, 0xBB, 0xCC, 0xDD}
			err = exr.ReadMagic(gblob.NewLittleEndianReader(in), &magic)
		})

		When("the input starts with the magic sequence", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x76, 0x2F, 0x31, 0x01, 0x02, 0x00})
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the four bytes in order", func() {
				Expect(magic).To(Equal(exr.Magic{0x76, 0x2F, 0x31, 0x01}))
			})

			It("consumes only the four bytes", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x02, 0x00}))
			})
		})

		When("the input starts with other bytes", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x89, 0x50, 0x4E, 0x47})
			})

			It("reads them without validating", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(magic).To(Equal(exr.Magic{0x89, 0x50, 0x4E, 0x47}))
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns io.EOF", func() {
				Expect(err).To(MatchError(io.EOF))
			})
		})

		When("the input is shorter than four bytes", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x76, 0x2F, 0x31})
			})

			It("returns io.ErrUnexpectedEOF", func() {
				Expect(err).To(MatchError(io.ErrUnexpectedEOF))
			})
		})
	})

	Describe("IsCorrect", func() {
		DescribeTable("compares against the magic sequence",
			func(magic exr.Magic, expected bool) {
				Expect(magic.IsCorrect()).To(Equal(expected))
			},
			Entry("the magic sequence", exr.Magic{0x76, 0x2F, 0x31, 0x01}, true),
			Entry("all zeros", exr.Magic{}, false),
			Entry("reversed byte order", exr.Magic{0x01, 0x31, 0x2F, 0x76}, false),
			Entry("last byte differs", exr.Magic{0x76, 0x2F, 0x31, 0x02}, false),
			Entry("first byte differs", exr.Magic{0x77, 0x2F, 0x31, 0x01}, false),
		)
	})
})
