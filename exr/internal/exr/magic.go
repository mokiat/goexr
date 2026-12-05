package exr

import "github.com/mokiat/gblob"

// Extension is the file extension, without the leading dot, used by
// OpenEXR image files.
const Extension = "exr"

// MagicSequence is the four-byte sequence with which every OpenEXR file
// starts. It is the little-endian encoding of the number 20000630.
var MagicSequence = [4]byte{0x76, 0x2F, 0x31, 0x01}

// Magic holds the four bytes found at the start of an OpenEXR file.
type Magic [4]byte

// ReadFrom reads exactly len(Magic) bytes from in into m.
//
// It returns an error if in holds fewer bytes than that: io.EOF if it is
// empty, io.ErrUnexpectedEOF if it ends part way. In the latter case m may
// be partially overwritten. It does not check whether the bytes read are
// correct; use IsCorrect for that.
func (m *Magic) ReadFrom(in gblob.TypedReader) error {
	return in.ReadBytes(m[:])
}

// IsCorrect reports whether m matches MagicSequence, meaning the input
// it was read from is an OpenEXR file.
func (m Magic) IsCorrect() bool {
	return m == MagicSequence
}
