package checks

// CISCheck represents the result of a CIS security benchmark check
type CISCheck struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Status           string `json:"status"`   // "pass", "fail", "not_applicable"
	Severity         string `json:"severity"` // "high", "medium", "low"
	Evidence         string `json:"evidence"`
	RemediationSteps string `json:"remediation_steps,omitempty"`
}

