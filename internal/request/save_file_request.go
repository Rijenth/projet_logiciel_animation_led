package request

type SaveFileRequest struct {
	Data     map[string]interface{} `json:"data"`
	Filename *string                `json:"filename"`
}
