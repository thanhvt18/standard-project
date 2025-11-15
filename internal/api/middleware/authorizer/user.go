package authorizer

type (
	GlobalUserInfo struct {
		Type     string                `json:"type"`
		Customer GlobalCustomerInfo    `json:"customer"`
		User     GlobalUserAccountInfo `json:"user"`
	}

	GlobalCustomerInfo struct {
		EwaId             int64  `json:"ewa_id"`
		CustomerServiceId int64  `json:"customer_service_id"`
		FullName          string `json:"full_name"`
		IamAccountId      string `json:"iam_account_id"`
	}

	GlobalUserAccountInfo struct {
		Id                int64             `json:"id"`
		Username          string            `json:"username"`
		Email             string            `json:"email"`
		AccessAllPartners bool              `json:"access_all_partners"`
		PartnerIds        []int64           `json:"partner_ids"`
		OrgIds            map[int64][]int64 `json:"org_ids"`
	}
)
