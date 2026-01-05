package dto

// HealthResponse 表示健康檢查響應
type HealthResponse struct {
	Status   string `json:"status"`
	Version  string `json:"version"`
	Database bool   `json:"database"`
	Redis    bool   `json:"redis"`
}
