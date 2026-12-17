package reference

import "testing"

func TestGroundAndNets(t *testing.T) {
	if !Ground().IsGround() || Ground().Name != "0" || (Net{Name: "GND"}).IsGround() {
		t.Fatal("canonical ground")
	}
	ns := Nets("IN", "0", "")
	if len(ns) != 3 || ns[0].Name != "IN" || !ns[1].IsGround() || ns[2].Name != "" {
		t.Fatal(ns)
	}
}
