package frac

// synthPipe is closed before the caller receives the series; a follow-up
// tag write after Close panics.
type synthPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *synthPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *synthPipe) tagRMS(name string, rms float64) {
	p.tags[name] = rms
}

func sealSynthPipe(s *Series) {
	p := &synthPipe{tags: map[string]float64{}}
	defer p.Close()
	p.Close()
	rms := 0.0
	if s != nil && len(s.Data) > 0 {
		rms = s.Data[0]
	}
	p.tagRMS(s.Name, rms)
}
