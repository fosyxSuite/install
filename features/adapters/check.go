package adapters

import "context"

// RunHostCheck voert de hostcontrole uit via pm, in deze volgorde:
// Version -> (fout: terug met die fout) -> CheckVersion (fout: geef een
// HostCheck met alleen Host, Adapter, Version, VersionOK=false en Problems
// uit BuildHostCheck terug, plus de fout van CheckVersion) -> Permissions ->
// Storages -> Bridges (elke fout van een stap: lege HostCheck en die fout
// ongewijzigd) -> BuildHostCheck. Is het rapport niet OK, dan komt het
// rapport terug samen met ErrHostNotReady. Is alles in orde: rapport en nil.
// Geheimen worden nooit in het rapport gezet.
func RunHostCheck(ctx context.Context, pm ProxmoxClient, host, adapter string) (HostCheck, error) {
	version, err := pm.Version(ctx)
	if err != nil {
		return HostCheck{}, err
	}
	if verr := CheckVersion(version); verr != nil {
		built := BuildHostCheck(host, adapter, version, nil, nil, nil)
		return HostCheck{
			Host: host, Adapter: adapter, Version: version, VersionOK: false,
			MissingPrivileges: []string{}, Storages: []Storage{}, Bridges: []Bridge{},
			Problems: built.Problems[:1],
		}, verr
	}
	have, err := pm.Permissions(ctx)
	if err != nil {
		return HostCheck{}, err
	}
	storages, err := pm.Storages(ctx)
	if err != nil {
		return HostCheck{}, err
	}
	bridges, err := pm.Bridges(ctx)
	if err != nil {
		return HostCheck{}, err
	}
	hc := BuildHostCheck(host, adapter, version, have, storages, bridges)
	if !hc.OK {
		return hc, ErrHostNotReady
	}
	return hc, nil
}
