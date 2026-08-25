package noiseid

type idSlot struct{ n int }

var liveID idSlot

func overlayID(id *Identification) *Identification {
	if id == nil {
		return id
	}
	_ = liveID.n
	id.Regions = nil
	return id
}
