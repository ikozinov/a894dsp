package cmdline

import (
	"a894dsp/pkg/a894dsp"
	"fmt"
)

func ShowSettings(data *a894dsp.DataAll) {
	// 4. Print all settings
	fmt.Printf("Bass: %d\n", data.Bass)
	fmt.Printf("Treble: %d\n", data.Treble)
	fmt.Printf("Sound Source: %d\n", data.Soundsource)

	for i := 0; i < a894dsp.OutputSoundNum; i++ {
		fmt.Printf("--- CH %d ---\n", i+1)
		fmt.Printf("  DivFrcControls Position: %d\n", data.DivFrcControls[i].Position)
		fmt.Printf("  DivFrcControls FrcDivValue: %d\n", data.DivFrcControls[i].FrcDivValue)
		fmt.Printf("  HPF Type: %s\n", a894dsp.CrossoverType[data.Hpftypes[i]])
		fmt.Printf("  LPF Type: %s\n", a894dsp.CrossoverType[data.Lpftypes[i]])
		fmt.Printf("  Xover HPF Freq: %d\n", data.OData[i].Xover.Hpf.F)
		fmt.Printf("  Xover HPF Type: %s\n", a894dsp.CrossoverType[data.OData[i].Xover.Hpf.T])
		fmt.Printf("  Xover LPF Freq: %d\n", data.OData[i].Xover.Lpf.F)
		fmt.Printf("  Xover LPF Type: %s\n", a894dsp.CrossoverType[data.OData[i].Xover.Lpf.T])
		fmt.Printf("  Delay: %d cm\n", data.Tdls[i])
		fmt.Printf("  Volume: %.2f dB\n", data.Settings[0][i])

		phaseStr := "0 degrees"
		if data.Settings[1][i] == 1 {
			phaseStr = "180 degrees"
		}
		fmt.Printf("  Phase: %s\n", phaseStr)

		muteStr := "ON"
		if data.Settings[2][i] == 1 {
			muteStr = "OFF"
		}
		fmt.Printf("  Mute: %s\n", muteStr)

		for j := 0; j < a894dsp.OutputSegNum; j++ {
			fmt.Printf("  EQ %d: Gain=%.2f dB, Freq=%d Hz, Q=%.2f\n",
				j+1,
				data.OData[i].Eq[j].G.Val,
				data.OData[i].Eq[j].F.Val,
				data.OData[i].Eq[j].Q.Val)
		}
	}
}
