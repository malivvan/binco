// Package fixed writes fixed-width numbers and timestamps to a wire.
//
// Values are written in little-endian byte order, using the width of their Go
// type. The encoding matches the buffer codecs of package fixed, so a payload
// written through one tree decodes through the other.
package fixed
