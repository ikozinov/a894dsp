package a894dsp

import (
	"bytes"
	"fmt"
)

func SaveToPhone(data *DataAll) string {
	return fmt.Sprintf("%s##%s", DeviceFlag, getMyData(data))
}

func getMyData(d *DataAll) string {
	var sb bytes.Buffer

	for i := 0; i < OutputSoundNum; i++ {
		packet := BufferMixConfigure(i, int(d.DivFrcControls[i].Position), int(d.DivFrcControls[i].FrcDivValue))
		sb.WriteString(Bytes2Hex(packet))
	}

	for i := 0; i < OutputSoundNum; i++ {
		for j := 0; j < RoutingSegNum; j++ {
			packet := BufferRscOutput(d.ChIns[i][j]*10.0, i, j)
			sb.WriteString(Bytes2Hex(packet))
		}
	}

	for i := 0; i < OutputSoundNum; i++ {
		for j := 0; j < OutputSegNum; j++ {
			packet := BufferEqGainOutput(d.OData[i].Eq[j].G.Val*10.0, i, j)
			sb.WriteString(Bytes2Hex(packet))
		}
	}

	for i := 0; i < OutputSoundNum; i++ {
		for j := 0; j < OutputSegNum; j++ {
			packet := BufferEqFrcOutput(d.OData[i].Eq[j].F.Val, i, j)
			sb.WriteString(Bytes2Hex(packet))
		}
	}

	for i := 0; i < OutputSoundNum; i++ {
		for j := 0; j < OutputSegNum; j++ {
			packet := BufferEqQOutput(d.OData[i].Eq[j].Q.Val, i, j)
			sb.WriteString(Bytes2Hex(packet))
		}
	}

	for i := 0; i < OutputSoundNum; i++ {
		sb.WriteString(Bytes2Hex(BufferHpftype(d.Hpftypes[i], i)))
		sb.WriteString(Bytes2Hex(BufferLpftype(d.Lpftypes[i], i)))
		sb.WriteString(Bytes2Hex(BufferHpassFs(d.OData[i].Xover.Hpf.F, i, d.OData[i].Xover.Hpf.T)))
		sb.WriteString(Bytes2Hex(BufferLpassFs(d.OData[i].Xover.Lpf.F, i, d.OData[i].Xover.Lpf.T)))
	}

	for i := 0; i < OutputSoundNum; i++ {
		sb.WriteString(Bytes2Hex(BufferDelay(d.Tdls[i], i)))
	}

	for i := 0; i < OutputSoundNum; i++ {
		sb.WriteString(Bytes2Hex(BufferVolOutput(d.Settings[0][i]*10.0, i)))
		sb.WriteString(Bytes2Hex(BufferPhaseOutput(d.Settings[1][i], i)))
		sb.WriteString(Bytes2Hex(BufferMuteOutput(d.Settings[2][i], i)))
	}

	for i := 0; i < InputSoundNum; i++ {
		for j := 0; j < InputSegNum; j++ {
			sb.WriteString(Bytes2Hex(BufferEqGainInput(d.BoostsInput[i][j], i, j)))
			sb.WriteString(Bytes2Hex(BufferEqF0Input(d.F0sInput[i][j], i, j)))
			sb.WriteString(Bytes2Hex(BufferEqQInput(d.QsInput[i][j], i, j)))
		}
		sb.WriteString(Bytes2Hex(BufferEqVolInput(d.VolsInput[i]*10.0, i)))
	}

	sb.WriteString(Bytes2Hex(BufferEqNoiseInput(d.NoisesInput[0], 0)))
	sb.WriteString(Bytes2Hex(BufferBass(d.Bass)))
	sb.WriteString(Bytes2Hex(BufferTreble(d.Treble)))
	sb.WriteString(Bytes2Hex(BufferSignalInput(d.Soundsource)))

	return sb.String()
}
