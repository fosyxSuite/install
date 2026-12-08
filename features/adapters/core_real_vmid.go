package adapters

// WithVMID zet het vmid van de container waarin Core wordt geplaatst (nodig voor StartCore).
func (c *RealCore) WithVMID(vmid int) *RealCore {
	c.vmid = vmid
	return c
}
