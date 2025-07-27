package types

type EHubEntity struct {
	ID       uint16  `json:"id"`
	Color    [3]byte `json:"color"`
	Universe uint8   `json:"universe"`
	RouterIP string  `json:"-"`
}
