package config

// Site is what running construction sites adds.
type Site struct {
	Trades        []string    `json:"trades"`
	Units         []string    `json:"units"`
	Weathers      []string    `json:"weathers"`
	Hazards       []string    `json:"hazards"`   // kinds of hazard that people report
	Topics        []string    `json:"topics"`    // of the talk before work, to choose from
	Checklist     []string    `json:"checklist"` // what is looked at before a machine starts
	PersonPapers  []PaperKind `json:"personPapers"`
	MachinePapers []PaperKind `json:"machinePapers"`
	DayHours      float64     `json:"dayHours"`
	WarnDays      float64     `json:"warnDays"` // before a paper runs out
	Slack         float64     `json:"slack"`    // percent a site may lie behind the even pace before it counts as late
}

// PaperKind is a sort of paper. Without a required one nobody and nothing should be at work. Its id stays for life.
type PaperKind struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
}

func siteDefaults() Site {
	return Site{
		Trades:        []string{"Chỉ huy trưởng", "Kỹ thuật hiện trường", "Cán bộ an toàn", "Lái máy", "Thợ sắt", "Thợ cốp pha", "Thợ nề", "Thợ hàn", "Thợ điện nước", "Lao động phổ thông"},
		Units:         []string{"m³", "m²", "m", "tấn", "cọc", "cái", "tầng"},
		Weathers:      []string{"Nắng", "Nhiều mây", "Mưa nhỏ", "Mưa to", "Gió mạnh"},
		Hazards:       []string{"Ngã cao", "Điện", "Vật rơi", "Máy, thiết bị", "Cháy nổ", "Hố đào", "Thiếu đồ bảo hộ", "Khác"},
		Topics:        []string{"Làm việc trên cao, đeo dây an toàn", "An toàn điện, kiểm tra dây và ổ cắm", "Không đứng trong tầm quay của máy", "Đội mũ, đi giày, mặc áo phản quang", "Sạt lở hố đào sau mưa", "Phòng cháy khi hàn cắt"},
		Checklist:     []string{"Dầu máy, nước làm mát", "Rò rỉ thủy lực", "Phanh, bánh xe, xích", "Cáp, móc, xi lanh", "Đèn, còi báo lùi", "Bình chữa cháy"},
		PersonPapers:  []PaperKind{{"contract", "Hợp đồng lao động", true}, {"safety", "Thẻ an toàn lao động", true}, {"health", "Giấy khám sức khỏe", true}, {"insurance", "Bảo hiểm tai nạn", true}, {"trade", "Chứng chỉ nghề", false}},
		MachinePapers: []PaperKind{{"inspection", "Kiểm định an toàn", true}, {"insurance", "Bảo hiểm máy", true}, {"registration", "Đăng ký xe máy", false}},
		DayHours:      8, WarnDays: 30, Slack: 5,
	}
}
