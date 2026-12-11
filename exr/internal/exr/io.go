package exr

import (
	"encoding/binary"
	"io"

	"github.com/mokiat/gblob"
)

// Deprecated: use Input and its methods instead.
func Read(in io.Reader, data any) error {
	return binary.Read(in, binary.LittleEndian, data)
}

// Input reads little-endian values from an underlying io.Reader and counts
// the bytes read, so that callers can tell how many bytes a value used.
//
// Input is itself an io.Reader, so it can be handed to code that expects
// one, and the bytes read that way are counted too.
//
// Input does not buffer: every read goes straight to the underlying reader,
// so reading from it directly in between keeps the two in step, though the
// bytes read that way are not counted.
//
// After any method returns an error, Offset is no longer meaningful and
// should not be relied upon: it may count bytes that were not read.
type Input struct {
	standardReader io.Reader
	typedReader    gblob.TypedReader
	offset         int64
}

var _ io.Reader = (*Input)(nil)

// InputFromReader returns an Input that reads from in, with its offset
// starting at zero.
func InputFromReader(in io.Reader) *Input {
	return &Input{
		standardReader: in,
		typedReader:    gblob.NewLittleEndianReader(in),
		offset:         0,
	}
}

// Offset returns the number of bytes read or skipped through i so far.
//
// It is only accurate as long as no method of i has returned an error.
func (i *Input) Offset() int64 {
	return i.offset
}

// Read implements io.Reader. It reads up to len(p) bytes from the
// underlying reader into p and adds the number of bytes read to the offset.
//
// Unlike the other methods, it counts only the bytes actually read, so the
// offset stays accurate even when it returns an error.
func (i *Input) Read(p []byte) (n int, err error) {
	n, err = i.standardReader.Read(p)
	i.offset += int64(n)
	return
}

// ReadUint8 reads a single byte. If the input is empty, it returns io.EOF.
func (i *Input) ReadUint8() (byte, error) {
	i.offset += 1
	return i.typedReader.ReadUint8()
}

// ReadInt32 reads a little-endian int32. If the input holds fewer than four
// bytes, it returns io.EOF when empty and io.ErrUnexpectedEOF otherwise.
func (i *Input) ReadInt32() (int32, error) {
	i.offset += 4
	return i.typedReader.ReadInt32()
}

// ReadUint64 reads a little-endian uint64. If the input holds fewer than
// eight bytes, it returns io.EOF when empty and io.ErrUnexpectedEOF
// otherwise.
func (i *Input) ReadUint64() (uint64, error) {
	i.offset += 8
	return i.typedReader.ReadUint64()
}

// ReadBytes reads exactly len(data) bytes into data. If the input holds
// fewer bytes, it returns io.EOF when empty and io.ErrUnexpectedEOF
// otherwise, in which case data may be partially overwritten.
func (i *Input) ReadBytes(data []byte) error {
	i.offset += int64(len(data))
	return i.typedReader.ReadBytes(data)
}

// SkipBytes moves past the next n bytes without returning them.
//
// If the underlying reader implements io.Seeker, it seeks instead of
// reading. Seeking past the end of the input may then succeed, in which case
// the error is only reported by the next read.
func (i *Input) SkipBytes(n int64) error {
	i.offset += n
	return i.typedReader.SkipBytes(int(n))
}

// ReadNullTerminatedString reads bytes up to and including the next null
// byte and returns them as a string, without the null byte.
//
// The length is not limited, so a missing terminator causes the rest of the
// input to be read. If the input ends before the terminator, an error is
// returned.
func (i *Input) ReadNullTerminatedString() (string, error) {
	var buffer []byte
	for {
		c, err := i.ReadUint8()
		if err != nil {
			return "", err
		}
		if c == 0 {
			break
		}
		buffer = append(buffer, c)
	}
	return string(buffer), nil
}
