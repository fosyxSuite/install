package cli

import "errors"

// errWizardNoNodes: de client kan geen nodes opvragen.
var errWizardNoNodes = errors.New("deze Proxmox-client kan geen nodes opvragen")

// errWizardNoStorage: de node heeft geen opslag die containers aankan.
var errWizardNoStorage = errors.New("er is geen opslag die containers (rootdir) aankan op deze node; maak er een aan in Proxmox")
