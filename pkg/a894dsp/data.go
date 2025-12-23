package a894dsp

var Fc99fc = []int16{20, 25, 32, 40, 50, 63, 80, 100, 125, 160, 200, 250, 315, 400, 500, 630, 800, 1000, 1250, 1600, 2000, 2500, 3150, 4000, 5000, 6300, 8000, 10000, 12500, 16000, 20000}

var CrossoverType = []string{
	"OFF",
	"Butterworth 6dB", "Butterworth 12dB", "Butterworth 18dB", "Butterworth 24dB", "Butterworth 36dB", "Butterworth 48dB",
	"Bessel 6dB", "Bessel 12dB", "Bessel 18dB", "Bessel 24dB", "Bessel 36dB", "Bessel 48dB",
	"Linkwitz-Riley 6dB", "Linkwitz-Riley 12dB", "Linkwitz-Riley 18dB", "Linkwitz-Riley 24dB", "Linkwitz-Riley 36dB", "Linkwitz-Riley 48dB",
}

const (
	OutputSoundNum = 9
	OutputSegNum   = 31
	RoutingSegNum  = 8
	InputSoundNum  = 3
	InputSegNum    = 9
	DeviceFlag     = "C0931"
)

type CHDivPosition int

const (
	NONE CHDivPosition = iota
	FL
	FR
	MIDLEFT
	MIDRIGHT
	RL
	RR
	FRONTMID
	REARMID
	LEFTSUB
	RIGHTSUB
	SUB
)

type CHFrcDiv int

const (
	FULL_FRC CHFrcDiv = iota
	HIGH_FRC
	MID_FRC
	LOW_FRC
	MID_HIGH_FRC
	MID_LOW_FRC
	LEFTSUB_FRC
	RIGHTSUB_FRC
	SUB_FRC
)

type CHDivControl struct {
	Position    CHDivPosition
	FrcDivValue CHFrcDiv
}

type DataBaseFloat struct {
	Val float32
	Max float32
	Min float32
}

type DataBaseShort struct {
	Val int16
	Max int16
	Min int16
}

type DataEq struct {
	G DataBaseFloat // Gain
	F DataBaseShort // Frequency
	Q DataBaseFloat // Q-factor
	T byte          // Type
	B byte          // Bypass
}

type DataXover struct {
	Hpf FreqPoint
	Lpf FreqPoint
}

type FreqPoint struct {
	F int16 // Frequency
	T byte  // Type
}

type DataDelay struct {
	Value int
}

type DataGain struct {
	G float32 // Gain
	P byte    // Phase
	B byte    // Mute
}

type DataOutput struct {
	Eq    []DataEq
	Xover DataXover
	Delay DataDelay
}

type DataAll struct {
	DivFrcControls []CHDivControl
	ChIns          [][]float64
	OData          []DataOutput
	Hpftypes       []int
	Lpftypes       []int
	Tdls           []int
	Settings       [][]float64
	BoostsInput    [][]int
	F0sInput       [][]float64
	QsInput        [][]float64
	VolsInput      []float64
	NoisesInput    []int
	Bass           int
	Treble         int
	Soundsource    int
}

func NewDataAll() *DataAll {
	d := &DataAll{
		DivFrcControls: make([]CHDivControl, OutputSoundNum),
		ChIns:          make([][]float64, OutputSoundNum),
		OData:          make([]DataOutput, OutputSoundNum),
		Hpftypes:       make([]int, OutputSoundNum),
		Lpftypes:       make([]int, OutputSoundNum),
		Tdls:           make([]int, OutputSoundNum),
		Settings:       make([][]float64, 3),
		BoostsInput:    make([][]int, InputSoundNum),
		F0sInput:       make([][]float64, InputSoundNum),
		QsInput:        make([][]float64, InputSoundNum),
		VolsInput:      make([]float64, InputSoundNum),
		NoisesInput:    make([]int, 1),
	}

	for i := 0; i < OutputSoundNum; i++ {
		d.OData[i].Eq = make([]DataEq, OutputSegNum)
		for j := 0; j < OutputSegNum; j++ {
			d.OData[i].Eq[j] = DataEq{
				G: DataBaseFloat{Val: 0.0, Min: -12.0, Max: 12.0},
				F: DataBaseShort{Val: Fc99fc[j], Min: 20, Max: 20000},
				Q: DataBaseFloat{Val: 2.0, Min: 0.3, Max: 9.9},
				T: 0,
				B: 0,
			}
		}
		d.ChIns[i] = make([]float64, RoutingSegNum)
		d.Hpftypes[i] = 0 // OFF
		d.Lpftypes[i] = 0 // OFF
	}

	for i := 0; i < 3; i++ {
		d.Settings[i] = make([]float64, OutputSoundNum)
	}

	for i := 0; i < InputSoundNum; i++ {
		d.BoostsInput[i] = make([]int, InputSegNum)
		d.F0sInput[i] = make([]float64, InputSegNum)
		d.QsInput[i] = make([]float64, InputSegNum)
	}

	// Set some default values based on the Java code
	d.DivFrcControls[0] = CHDivControl{Position: FL, FrcDivValue: FULL_FRC}
	d.DivFrcControls[1] = CHDivControl{Position: FR, FrcDivValue: FULL_FRC}
	d.DivFrcControls[2] = CHDivControl{Position: RL, FrcDivValue: FULL_FRC}
	d.DivFrcControls[3] = CHDivControl{Position: RR, FrcDivValue: FULL_FRC}
	d.DivFrcControls[4] = CHDivControl{Position: LEFTSUB, FrcDivValue: LEFTSUB_FRC}
	d.DivFrcControls[5] = CHDivControl{Position: RIGHTSUB, FrcDivValue: RIGHTSUB_FRC}
	d.DivFrcControls[6] = CHDivControl{Position: NONE, FrcDivValue: FULL_FRC}
	d.DivFrcControls[7] = CHDivControl{Position: NONE, FrcDivValue: FULL_FRC}
	// In Java code Olen is 9, so I'll add one more
	if OutputSoundNum > 8 {
		d.DivFrcControls[8] = CHDivControl{Position: NONE, FrcDivValue: FULL_FRC}
	}

	for i := 0; i < OutputSoundNum; i++ {
		d.OData[i].Xover.Hpf.F = 20
		d.OData[i].Xover.Lpf.F = 20000
	}

	return d
}
