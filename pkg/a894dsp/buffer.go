package a894dsp

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Bytes2Hex converts a byte slice to its hexadecimal string representation.
func Bytes2Hex(data []byte) string {
	return fmt.Sprintf("%X", data)
}

func BufferMixConfigure(ch, position, frcDivValue int) []byte {
	return bufferFinished(byte(ch), 26, byte(position), intToBytes(int32(frcDivValue)))
}

func BufferRscOutput(val float64, ch, seg int) []byte {
	return bufferFinished(byte(seg), 34, byte(ch), intToBytes(int32(val)))
}

func BufferEqGainOutput(val float32, ch, seg int) []byte {
	return bufferFinished(byte(ch), 6, byte(seg), intToBytes(int32(val)))
}

func BufferEqFrcOutput(val int16, ch, seg int) []byte {
	return bufferFinished(byte(ch), 7, byte(seg), intToBytes(int32(val)))
}

func BufferEqQOutput(val float32, ch, seg int) []byte {
	intValue := int32(val * 100)
	return bufferFinished(byte(ch), 8, byte(seg), intToBytes(intValue))
}

func BufferHpftype(val int, ch int) []byte {
	// The original Java code seems to put the type in the 4th byte of the data payload.
	data := intToBytes(0)
	data[3] = byte(val)
	return bufferFinished(byte(ch), 36, 0, data)
}

func BufferLpftype(val int, ch int) []byte {
	// The original Java code seems to put the type in the 4th byte of the data payload.
	data := intToBytes(0)
	data[3] = byte(val)
	return bufferFinished(byte(ch), 37, 0, data)
}

func BufferHpassFs(f int16, ch int, t byte) []byte {
	return bufferFinished(byte(ch), 9, t, intToBytes(int32(f)))
}

func BufferLpassFs(f int16, ch int, t byte) []byte {
	return bufferFinished(byte(ch), 10, t, intToBytes(int32(f)))
}

func BufferDelay(val int, ch int) []byte {
	// The command ID for delay is 11 (Base.Mix in Buffer.java)
	return bufferFinished(byte(ch), 11, 0, intToBytes(int32(val)))
}

func BufferVolOutput(val float64, ch int) []byte {
	return bufferFinished(byte(ch), 13, 0, intToBytes(int32(val)))
}

func BufferPhaseOutput(val float64, ch int) []byte {
	return bufferFinished(byte(ch), 15, 0, intToBytes(int32(val)))
}

func BufferMuteOutput(val float64, ch int) []byte {
	return bufferFinished(byte(ch), 14, 0, intToBytes(int32(val)))
}

func BufferEqGainInput(val int, ch, seg int) []byte {
	return bufferFinished(byte(ch), 1, byte(seg), intToBytes(int32(val)))
}

func BufferEqF0Input(val float64, ch, seg int) []byte {
	return bufferFinished(byte(ch), 2, byte(seg), intToBytes(int32(val)))
}

func BufferEqQInput(val float64, ch, seg int) []byte {
	return bufferFinished(byte(ch), 3, byte(seg), intToBytes(int32(math.Round(val*100))))
}

func BufferEqVolInput(val float64, ch int) []byte {
	return bufferFinished(byte(ch), 4, 0, intToBytes(int32(val)))
}

func BufferEqNoiseInput(val int, ch int) []byte {
	return bufferFinished(byte(ch), 5, 0, intToBytes(int32(val)))
}

func BufferBass(val int) []byte {
	return bufferFinished(0, 49, 0, intToBytes(int32(val)))
}

func BufferTreble(val int) []byte {
	return bufferFinished(0, 50, 0, intToBytes(int32(val)))
}

func BufferSignalInput(val int) []byte {
	return bufferFinished(0, 35, 0, intToBytes(int32(val)))
}

const (
	begin byte = 0xAA
	end   byte = 0xBB
)

// bufferFinished creates the final 9-byte packet.
func bufferFinished(b1, b2, b3 byte, data []byte) []byte {
	if len(data) != 4 {
		// Or handle error appropriately
		panic("data must be 4 bytes long")
	}
	return []byte{begin, b1, b2, b3, data[0], data[1], data[2], data[3], end}
}

// intToBytes converts an integer to a 4-byte little-endian slice.
func intToBytes(v int32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, uint32(v))
	return b
}
