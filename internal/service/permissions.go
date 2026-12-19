package service

type Perm int64

const (
	PermAdmin Perm = 1 << iota
	PermManageUsers
	PermManageDomains
	PermManageMailboxes
	PermViewAll
)

func (p Perm) Has(want Perm) bool {
	return p&PermAdmin != 0 || p&want == want
}
