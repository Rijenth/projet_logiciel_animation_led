package request

type SaveRequest struct {
	Data     map[string]interface{} `json:"data"`
	Filename *string                `json:"filename"`
}
