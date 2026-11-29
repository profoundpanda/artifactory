package access

import "github.com/profoundpanda/postview-oss/internal/domain"

// DeletedRule closes trashed artifacts to everything except restoring or purging them.
var DeletedRule = RuleFunc(func(p Principal, action Action, a *domain.Artifact) Decision {
	if a.DeletedAt != nil && action != Manage {
		return Deny
	}
	return Abstain
})

var AdminRule = RuleFunc(func(p Principal, _ Action, _ *domain.Artifact) Decision {
	if p.User.IsAdmin() {
		return Allow
	}
	return Abstain
})

var OwnerRule = RuleFunc(func(p Principal, _ Action, a *domain.Artifact) Decision {
	if p.User != nil && p.User.ID == a.OwnerID {
		return Allow
	}
	return Abstain
})

var LevelRule = RuleFunc(func(p Principal, action Action, a *domain.Artifact) Decision {
	switch action {
	case View:
		switch a.Access {
		case domain.AccessPublic:
			return Allow
		case domain.AccessPublicPassword:
			if p.Authenticated() || p.Unlocked[a.ID] {
				return Allow
			}
		case domain.AccessInternalView, domain.AccessInternalWrite:
			if p.Authenticated() {
				return Allow
			}
		}
	case Write:
		if a.Access == domain.AccessInternalWrite && p.Authenticated() {
			return Allow
		}
	}
	return Abstain
})
