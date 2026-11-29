package appdata

// Caller is who is reading or writing data, as already resolved by the access
// policy for this artifact.
type Caller struct {
	UserID    string
	CanWrite  bool
	CanManage bool
}

func (c Caller) Authenticated() bool { return c.UserID != "" }

// allows reports whether the caller meets level. owner is the document's
// creator and only matters for LevelOwn. Writes always require sign-in.
func (c Caller) allows(l Level, owner string, write bool) bool {
	if write && !c.Authenticated() {
		return false
	}
	switch l {
	case LevelViewer:
		return true
	case LevelMember:
		return c.Authenticated()
	case LevelOwn:
		if owner == "" && write {
			return c.Authenticated()
		}
		return c.CanWrite || (c.Authenticated() && owner == c.UserID)
	case LevelEditor:
		return c.CanWrite
	case LevelOwner:
		return c.CanManage
	}
	return false
}
