package governance

type Action string

const (
	ActionModify Action = "修改"
	ActionMerge  Action = "合并"
	ActionDelete Action = "删除"
	ActionAdd    Action = "新增"
)

func RecommendedAction(issueType string) Action {
	switch issueType {
	case "duplicate", "duplicate_or_near_duplicate", "rule_conflict":
		return ActionMerge
	case "coverage_gap":
		return ActionAdd
	default:
		return ActionModify
	}
}
