package constants

type ScenarioStatus string

const (
	ScenarioStatusDraft         ScenarioStatus = "draft"
	ScenarioStatusPendingReview ScenarioStatus = "pending_review"
	ScenarioStatusApproved      ScenarioStatus = "approved"
	ScenarioStatusArchived      ScenarioStatus = "archived"
)

type Role string

const (
	RoleEngineer Role = "engineer"
	RoleReviewer Role = "reviewer"
	RoleAdmin    Role = "admin"
)

func ValidScenarioStatus(value string) bool {
	switch ScenarioStatus(value) {
	case ScenarioStatusDraft, ScenarioStatusPendingReview, ScenarioStatusApproved, ScenarioStatusArchived:
		return true
	default:
		return false
	}
}

// CanTransitionScenario encodes the legal lifecycle of a fan scenario:
//
//	draft ──提交复核──▶ pending_review ──批准──▶ approved ──归档──▶ archived
//	                          ▲── 驳回(需原因) ──┘
//
// approved 不可回退到 pending_review，archived 为终态不可重新激活为 draft。
// 这样非法流转在状态层就被拒绝，authorizeTransition 再按角色二次校验。
func CanTransitionScenario(from, to ScenarioStatus) bool {
	switch from {
	case ScenarioStatusDraft:
		return to == ScenarioStatusPendingReview
	case ScenarioStatusPendingReview:
		return to == ScenarioStatusApproved || to == ScenarioStatusDraft
	case ScenarioStatusApproved:
		return to == ScenarioStatusArchived
	default:
		return false
	}
}

func ValidRole(value string) bool {
	switch Role(value) {
	case RoleEngineer, RoleReviewer, RoleAdmin:
		return true
	default:
		return false
	}
}
