package taxonomy

// 单位换算：把各长度单位统一换算为微米（µm），用于测量值
// 与分类键范围的比较，避免"测量单位冲突"直接导致误判。

// unitToMicron 是常见单位到微米的换算系数（乘数）。
// 注意 1 mm = 1000 µm：毫米测量值必须按真实系数换算后再与
// 分类键的微米区间比较，否则会静默漏判超界。
var unitToMicron = map[string]float64{
	"µm": 1,
	"um": 1,
	"μm": 1,
	"nm": 0.001,
	"mm": 1000,
	"cm": 10000,
}

// ToMicron 把任意支持单位的值换算为微米；未知单位原样返回。
func ToMicron(v float64, unit string) float64 {
	if mul, ok := unitToMicron[unit]; ok {
		return v * mul
	}
	return v
}

// Units 返回支持的换算单位列表。
func Units() []string {
	out := make([]string, 0, len(unitToMicron))
	for k := range unitToMicron {
		out = append(out, k)
	}
	return out
}

// Convert 在支持的单位之间转换。
func Convert(v float64, from, to string) (float64, bool) {
	f, ok1 := unitToMicron[from]
	t, ok2 := unitToMicron[to]
	if !ok1 || !ok2 {
		return 0, false
	}
	return v * f / t, true
}
