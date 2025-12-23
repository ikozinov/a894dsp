package a894dsp

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

func Deserialize(hexData string) (*DataAll, error) {
	data, err := hexToBytes(hexData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex string: %w", err)
	}

	d := NewDataAll()

	if len(data)%9 != 0 {
		return nil, fmt.Errorf("invalid data length: not a multiple of 9")
	}

	for i := 0; i < len(data); i += 9 {
		packet := data[i : i+9]
		if packet[0] != begin || packet[8] != end {
			return nil, fmt.Errorf("invalid packet format at position %d", i)
		}

		ch := int(packet[1])
		cmd := int(packet[2])
		seg := int(packet[3])
		valBytes := packet[4:8]
		valInt32 := bytesToInt32(valBytes)

		if cmd == 34 { // Special case for BufferRscOutput
			seg = int(packet[1])
			ch = int(packet[3])
		}

		switch cmd {
		case 26: // BufferMixConfigure
			d.DivFrcControls[ch].Position = CHDivPosition(seg)
			d.DivFrcControls[ch].FrcDivValue = CHFrcDiv(valInt32)
		case 34: // BufferRscOutput
			d.ChIns[ch][seg] = float64(valInt32) / 10.0
		case 6: // BufferEqGainOutput
			d.OData[ch].Eq[seg].G.Val = float32(valInt32) / 10.0
		case 7: // BufferEqFrcOutput
			d.OData[ch].Eq[seg].F.Val = int16(valInt32)
		case 8: // BufferEqQOutput
			d.OData[ch].Eq[seg].Q.Val = float32(valInt32) / 100.0
		case 36: // BufferHpftype
			d.Hpftypes[ch] = int(valBytes[3])
		case 37: // BufferLpftype
			d.Lpftypes[ch] = int(valBytes[3])
		case 9: // BufferHpassFs
			d.OData[ch].Xover.Hpf.F = int16(valInt32)
			d.OData[ch].Xover.Hpf.T = byte(seg)
		case 10: // BufferLpassFs
			d.OData[ch].Xover.Lpf.F = int16(valInt32)
			d.OData[ch].Xover.Lpf.T = byte(seg)
		case 11: // BufferDelay
			d.Tdls[ch] = int(valInt32)
		case 13: // BufferVolOutput
			d.Settings[0][ch] = float64(valInt32) / 10.0
		case 15: // BufferPhaseOutput
			d.Settings[1][ch] = float64(valInt32)
		case 14: // BufferMuteOutput
			d.Settings[2][ch] = float64(valInt32)
		case 1: // BufferEqGainInput
			d.BoostsInput[ch][seg] = int(valInt32)
		case 2: // BufferEqF0Input
			d.F0sInput[ch][seg] = float64(valInt32)
		case 3: // BufferEqQInput
			d.QsInput[ch][seg] = float64(valInt32) / 100.0
		case 4: // BufferEqVolInput
			d.VolsInput[ch] = float64(valInt32) / 10.0
		case 5: // BufferEqNoiseInput
			d.NoisesInput[ch] = int(valInt32)
		case 49: // BufferBass
			d.Bass = int(valInt32)
		case 50: // BufferTreble
			d.Treble = int(valInt32)
		case 35: // BufferSignalInput
			d.Soundsource = int(valInt32)
		}
	}

	return d, nil
}

func hexToBytes(hexStr string) ([]byte, error) {
	return hex.DecodeString(hexStr)
}

func bytesToInt32(b []byte) int32 {
	return int32(binary.BigEndian.Uint32(b))
}
