package hosts

import "errors"

// ErrLicenseLimit: het maximum aantal hosts van de licentiesleutel is bereikt.
var ErrLicenseLimit = errors.New("het maximum aantal hosts van de licentiesleutel is bereikt")

// WithLimit zet het maximum aantal hosts (uit de licentie). n < MaxHosts geeft MaxHosts.
func (r *Repository) WithLimit(n int) *Repository {
	r.limit = max(n, MaxHosts)
	return r
}

// limitError geeft de fout als er al total hosts zijn: ErrHostLimit bij de community-limiet (1),
// ErrLicenseLimit bij een hogere limiet uit een licentie, anders nil.
func (r *Repository) limitError(total int) error {
	limit := max(r.limit, MaxHosts)
	if total < limit {
		return nil
	}
	if limit > MaxHosts {
		return ErrLicenseLimit
	}
	return ErrHostLimit
}
