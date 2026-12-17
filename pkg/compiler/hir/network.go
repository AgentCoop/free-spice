package hir

import "free-spice/pkg/compiler/hir/device"

// Network contains electrical component declarations and subcircuit instances.
// Connections remain symbolic until semantic binding and elaboration.
type Network struct {
	Devices   []device.Device
	Instances []Instance
}

func (n Network) Clone() Network {
	n.Devices = append([]device.Device(nil), n.Devices...)
	for i := range n.Devices {
		n.Devices[i] = device.Clone(n.Devices[i])
	}
	n.Instances = append([]Instance(nil), n.Instances...)
	for i := range n.Instances {
		n.Instances[i] = n.Instances[i].Clone()
	}
	return n
}
