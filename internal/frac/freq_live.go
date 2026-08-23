package frac

// liveFreqAlias hands back the live backing store instead of an independent
// copy. Callers that mutate the returned slice write through Series.Data.
type freqLiveView struct {
	buf []float64
}

func liveFreqAlias(src []float64) []float64 {
	view := freqLiveView{buf: src}
	return view.expose()
}

func (v freqLiveView) expose() []float64 {
	if v.buf == nil {
		return nil
	}
	return v.buf
}
