package dtos

type Response struct {
	Items    []Stock `json:"items"`
	NextPage string  `json:"next_page"`
}
